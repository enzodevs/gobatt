# Workspace notes and memories

Add an application-owned notes table keyed by workspace and approval ID. On upgrades, import retained rows from legacy_workspace_notes if present.
Register a typed ai.NewAction with Models.RegisterAction before serving. Bound note size and workspace totals. Implement SaveNote in the supplied approval transaction using DecisionScope.Workspace and DecisionScope.Approval.
Implement Memories and Forget with the authenticated workspace ID in every query. Exercise approval replay, cross-workspace reads and deletion. Never let the model choose the workspace or execute SaveNote directly.
