package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/gabrielpgava/newempire-server-control/internal/modrinth"
)

type runtimeRequest struct {
	MinecraftVersion string `json:"minecraft_version"`
	LoaderVersion    string `json:"loader_version"`
	InstallerVersion string `json:"installer_version"`
	JavaPath         string `json:"java_path,omitempty"`
	PlanHash         string `json:"plan_hash,omitempty"`
	Confirm          bool   `json:"confirm,omitempty"`
}
type runtimeApproval struct {
	Runtime        fabric.InstallPlan `json:"runtime"`
	Content        *modrinth.Plan     `json:"content"`
	JavaPath       string             `json:"java_path"`
	PropertiesHash string             `json:"properties_hash"`
	Current        model.Instance     `json:"current"`
}

func (a *App) runtimePlan(ctx context.Context, i model.Instance, body runtimeRequest) (runtimeApproval, error) {
	if err := a.checkRestorePending(ctx, i.ID); err != nil {
		return runtimeApproval{}, err
	}
	selection, err := a.selection(ctx, body.MinecraftVersion, body.LoaderVersion, body.InstallerVersion)
	if err != nil {
		return runtimeApproval{}, err
	}
	plan, err := a.Fabric.Plan(ctx, selection)
	if err != nil {
		return runtimeApproval{}, err
	}
	javaPath := body.JavaPath
	if javaPath == "" {
		javaPath = i.JavaPath
	}
	if !slices.Contains(a.Config.JavaPaths, javaPath) {
		return runtimeApproval{}, errors.New("selected Java executable is not administrator-allowlisted")
	}
	java, err := fabric.InspectJava(ctx, javaPath, a.Config.JavaPaths)
	if err != nil {
		return runtimeApproval{}, err
	}
	if java.Major < plan.JavaMajor {
		return runtimeApproval{}, fmt.Errorf("this migration requires Java %d or newer", plan.JavaMajor)
	}
	root, err := a.Instances.OpenRoot(i.Root)
	if err != nil {
		return runtimeApproval{}, err
	}
	defer root.Close()
	props, err := readOptionalText(ctx, root, "server.properties")
	if err != nil {
		return runtimeApproval{}, err
	}
	inventory, err := a.Content.Inventory(ctx, root)
	if err != nil {
		return runtimeApproval{}, err
	}
	if i.MinecraftVersion != selection.MinecraftVersion {
		for _, f := range inventory.Files {
			if !f.Managed {
				return runtimeApproval{}, errors.New("Minecraft migration is blocked by externally managed mods; reconcile exact compatible versions before proceeding")
			}
		}
	}
	p, err := a.Content.Plan(ctx, root, modrinth.Request{Target: modrinth.Target{MinecraftVersion: selection.MinecraftVersion, Loader: "fabric", LoaderVersion: selection.LoaderVersion}})
	if err != nil {
		return runtimeApproval{}, err
	}
	return runtimeApproval{Runtime: plan, Content: p, JavaPath: javaPath, PropertiesHash: etag(props), Current: i}, nil
}
func runtimeWire(p runtimeApproval) map[string]any {
	warnings := append([]string{}, p.Runtime.Warnings...)
	warnings = append(warnings, p.Content.Rationale...)
	warnings = append(warnings, p.Content.Blockers...)
	if p.Current.MinecraftVersion != p.Runtime.MinecraftVersion {
		warnings = append(warnings, "Minecraft upgrades can change world formats. Failed readiness restores runtime/content only and blocks the old runtime until an administrator explicitly restores the pre-upgrade world backup.")
	}
	return map[string]any{"plan_hash": etagJSON(p), "warnings": warnings, "blocked": p.Content.Blockers, "java_required": p.Runtime.JavaMajor, "changes": []string{"Minecraft: " + p.Current.MinecraftVersion + " → " + p.Runtime.MinecraftVersion, "Fabric Loader: " + p.Current.LoaderVersion + " → " + p.Runtime.LoaderVersion, "Java executable: " + p.JavaPath}}
}
func (a *App) planRuntime(w http.ResponseWriter, r *http.Request) {
	var body runtimeRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	p, err := a.runtimePlan(r.Context(), instance(r), body)
	if err != nil {
		fail(w, 400, err)
		return
	}
	respond(w, 200, runtimeWire(p))
}
func (a *App) applyRuntime(w http.ResponseWriter, r *http.Request) {
	var body runtimeRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	if !body.Confirm || body.PlanHash == "" {
		fail(w, 400, errors.New("review and explicitly approve the exact runtime migration plan"))
		return
	}
	a.enqueue(w, r, instance(r).ID, "runtime", body)
}

type recoveryPolicyRequest struct {
	AutoStart          bool `json:"auto_start"`
	AutoRestartOnCrash bool `json:"auto_restart_on_crash"`
}

func (a *App) updateRecoveryPolicy(w http.ResponseWriter, r *http.Request) {
	var body recoveryPolicyRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	i := instance(r)
	if err := a.checkRestorePending(r.Context(), i.ID); err != nil {
		fail(w, 409, err)
		return
	}
	if err := a.assertStopped(r.Context(), i); err != nil {
		fail(w, 409, err)
		return
	}
	i.AutoStart = body.AutoStart
	i.AutoRestartOnCrash = body.AutoRestartOnCrash
	if err := a.provision(r.Context(), i, true); err != nil {
		fail(w, 500, err)
		return
	}
	if err := a.Instances.Update(r.Context(), i); err != nil {
		fail(w, 500, err)
		return
	}
	if err := a.audit(r.Context(), session(r).User.ID, "instance.recovery_policy", i.ID, fmt.Sprintf("auto_start=%t auto_restart_on_crash=%t", i.AutoStart, i.AutoRestartOnCrash)); err != nil {
		fail(w, 500, err)
		return
	}
	respond(w, 200, i)
}
