# Workspace instructions

Store application preferences in a workspace-keyed table. Migrate any retained legacy_workspace_instructions rows into it. Resolve membership and enforce edit permission before updating preferences. Limit instruction length and read only the current workspace at turn admission.
Test that one workspace cannot read or update another workspace’s preferences. Keep application instructions separate from retrieved document text.
