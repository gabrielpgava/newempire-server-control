# New Empire Server Control Domain Context

This glossary defines the product terms used when discussing administration of Minecraft servers through New Empire Server Control.

## Product and runtime

**Panel**:
New Empire Server Control itself: the local control plane installed on a target server to manage Minecraft instances on that host.
_Avoid_: Coolify deployment, panel instance

**Host**:
The Linux server where the panel is installed and where its managed Minecraft instances run.
_Avoid_: tenant, cloud provider

**Minecraft instance**:
One independently managed Minecraft Java/Fabric server with its own identity, configuration, data, network ports, and operating state.
_Avoid_: panel, installation

**Instance lifecycle**:
The operating state and administrative actions of one Minecraft instance, independent of the panel's own service lifecycle.
_Avoid_: panel restart state

**Instance duplication**:
A separate managed instance created from a stopped source after an administrator reviews included content; it receives its own identity, service account, paths, RCON credential, and ports while leaving the source unchanged.
_Avoid_: live clone, instance alias

**Instance archive**:
A recoverable state that removes an instance from active administration only after a verified safety backup; the instance keeps its identity and data, and restoration does not start Minecraft.
_Avoid_: permanent deletion, automatic expiry

## Operations and content

**Job**:
A durable record of a long-running operation associated with an instance, including its state, progress, outcome, and recovery information.
_Avoid_: request accepted, background thread

**Backup**:
A point-in-time, integrity-checked copy of selected instance data intended to support recovery.
_Avoid_: unsynchronized file copy

**Minecraft save coordination**:
A controlled pause and resume of world writes around an online backup; if the panel restarts during the pause, the instance remains blocked from new work until a recovery operation restores saving or confirms the Minecraft process stopped.
_Avoid_: fire-and-forget save-off

**Restore**:
A controlled replacement of selected instance data from a backup after reviewing its effects and preserving a recovery point for the current data.
_Avoid_: overwrite, rollback of the entire host

**Managed mod**:
A mod whose project/version or pinned file identity is tracked by the panel.
_Avoid_: any JAR found in the mods directory

**Unmanaged mod**:
A mod file not tracked as panel-managed; it must remain unchanged unless an administrator reviews and confirms the action.
_Avoid_: invalid mod

## Deployment scope

**Coolify-like panel**:
A product analogy for a self-hosted control panel. It does not mean that New Empire Server Control is deployed inside Coolify.
_Avoid_: Coolify integration
