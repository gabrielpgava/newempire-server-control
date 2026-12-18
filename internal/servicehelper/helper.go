package servicehelper

import (
	"context"
	"errors"
	"io"
	"os"
	"strconv"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

// RefuseRootHTTP must run before the HTTP listener is opened.
func RefuseRootHTTP() error {
	if os.Geteuid() == 0 || os.Getuid() == 0 {
		return errors.New("refusing to run the HTTP panel as root; use the unprivileged panel service")
	}
	return nil
}

func dispatch(ctx context.Context, r runner, req request, m manifest) ([]byte, error) {
	if req.op == "panel-update" {
		return dispatchPanelUpdate(ctx, r)
	}
	return dispatchInstanceOperation(ctx, r, req, m)
}

func dispatchInstanceOperation(ctx context.Context, r runner, req request, m manifest) ([]byte, error) {
	switch req.op {
	case "protect", "start", "restart":
		out, err := dispatchProtectedOperation(ctx, r, req, m.Instance)
		if err != nil {
			return out, err
		}
		if req.op == "start" && m.Instance.AutoStart {
			if _, enableErr := r.run(ctx, systemctl, nil, "enable", unitName(req.id)); enableErr != nil {
				return out, enableErr
			}
		}
		return out, nil
	case "stop":
		out, err := r.run(ctx, systemctl, nil, "stop", unitName(req.id))
		if err != nil {
			return out, err
		}
		if m.Instance.AutoStart {
			if _, disableErr := r.run(ctx, systemctl, nil, "disable", unitName(req.id)); disableErr != nil {
				return out, disableErr
			}
		}
		return out, nil
	case "status":
		return dispatchStatus(ctx, r, req.id)
	case "logs":
		return dispatchLogs(ctx, r, req)
	default:
		return nil, errors.New("unsupported runtime operation")
	}
}

func dispatchPanelUpdate(ctx context.Context, r runner) ([]byte, error) {
	return r.run(ctx, systemctl, nil, "start", "--no-block", "new-empire-update.service")
}

func dispatchProtectedOperation(ctx context.Context, r runner, req request, instance model.Instance) ([]byte, error) {
	if err := protectRCON(ctx, r, instance); err != nil {
		return nil, err
	}
	if req.op == "protect" {
		return nil, nil
	}
	return r.run(ctx, systemctl, nil, req.op, unitName(req.id))
}

func dispatchStatus(ctx context.Context, r runner, id string) ([]byte, error) {
	unit := unitName(id)
	loaded, err := r.run(ctx, systemctl, nil, "show", "--property=LoadState", "--value", unit)
	if err != nil || string(loaded) != "loaded\n" {
		return nil, errors.New("registered systemd unit is not loaded")
	}
	return r.run(ctx, systemctl, nil, "show", "--property="+statusFields, unit)
}

func dispatchLogs(ctx context.Context, r runner, req request) ([]byte, error) {
	unit := unitName(req.id)
	return r.run(ctx, journalctl, nil, "--unit="+unit, "--lines="+strconv.Itoa(req.lines), "--output=json", "--no-pager", "--quiet")
}

// Run implements the validated, restricted runtime-helper CLI.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	req, err := parseRequest(args)
	if err != nil {
		return err
	}
	return runPlatform(ctx, req, stdin, stdout)
}

// InstallService consumes one bounded model.Instance JSON document from a root operator.
func InstallService(ctx context.Context, stdin io.Reader) error {
	return installPlatform(ctx, stdin)
}
