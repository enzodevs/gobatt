# Workspace notes and memories

Add an application-owned notes table keyed by workspace and approval ID.
Register a typed ai.NewAction with Models.RegisterAction before serving. Bound note size and workspace totals. Store the approved change in the supplied approval transaction using DecisionScope.Workspace and DecisionScope.Approval.
Implement reads and deletes with the authenticated workspace ID in every query. Exercise approval replay, cross-workspace reads and deletion. Never let the model choose the workspace or write directly.
