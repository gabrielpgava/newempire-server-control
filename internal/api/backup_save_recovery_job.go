package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func (a *App) restoreOnlineBackupSaving(ctx context.Context, instance model.Instance, allowStop bool) (string, error) {
	status, err := a.runtimeStatus(ctx, instance)
	if err != nil {
		return "", err
	}
	if status.PID == 0 && (status.State == "offline" || status.State == "crashed") {
		return "server-stopped", nil
	}
	_, saveErr := a.runtimeCommand(ctx, instance, "save-on")
	if saveErr == nil {
		return "save-on", nil
	}
	if !allowStop {
		return "", fmt.Errorf("re-enable Minecraft saving without stopping the server: %w", saveErr)
	}
	if err := a.stopMinecraft(ctx, instance); err != nil {
		return "", errors.Join(fmt.Errorf("re-enable Minecraft saving: %w", saveErr), fmt.Errorf("stop Minecraft: %w", err))
	}
	if err := a.assertStopped(ctx, instance); err != nil {
		return "", errors.Join(fmt.Errorf("re-enable Minecraft saving: %w", saveErr), err)
	}
	return "server-stopped-after-save-on-failure", nil
}

func (a *App) clearBackupSaveRecovery(ctx context.Context, instanceID, backupJobID string) error {
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var raw string
	err = tx.QueryRowContext(ctx, "SELECT value FROM settings WHERE key=?", backupSaveRecoveryKey(instanceID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var current backupSaveRecoveryRecord
	if err := json.Unmarshal([]byte(raw), &current); err != nil {
		return err
	}
	if current.BackupJobID != backupJobID {
		return errors.New("online backup save recovery state changed before it could be cleared")
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM settings WHERE key=?", backupSaveRecoveryKey(instanceID)); err != nil {
		return err
	}
	return tx.Commit()
}

func (a *App) finishBackupSaveRecovery(ctx context.Context, instanceID string, record backupSaveRecoveryRecord, actor, recoveryJobID, method string) error {
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var raw string
	err = tx.QueryRowContext(ctx, "SELECT value FROM settings WHERE key=?", backupSaveRecoveryKey(instanceID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var current backupSaveRecoveryRecord
	if err := json.Unmarshal([]byte(raw), &current); err != nil {
		return err
	}
	if current.BackupJobID != record.BackupJobID {
		return errors.New("online backup save recovery state changed before completion")
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM settings WHERE key=?", backupSaveRecoveryKey(instanceID)); err != nil {
		return err
	}
	now := time.Now().Unix()
	if model.ValidID(record.BackupJobID) {
		message := "Panel restart interrupted the online backup; Minecraft saving is safe again. Verify existing backups and request a new backup if needed."
		if _, err := tx.ExecContext(ctx, "UPDATE jobs SET state='failed',error=?,finished_at=? WHERE id=? AND state='interrupted'", message, now, record.BackupJobID); err != nil {
			return err
		}
	}
	detail := fmt.Sprintf("Restored Minecraft save state using %s; recovery job %s", method, recoveryJobID)
	if _, err := tx.ExecContext(ctx, "INSERT INTO audit(time,user_id,action,instance_id,detail) VALUES(?,?,?,?,?)", now, actor, "backup.save_recovered", instanceID, detail); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.Jobs.Revision.Add(1)
	return nil
}
