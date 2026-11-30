---
name: gobatt
description: Extend and maintain this generated Go backend.
metadata:
  gobatt-version: "@@version@@"
  lockset: "@@lockset@@"
---
A battery ships hard-to-get-right, product-neutral infrastructure. Put application-specific features in recipes.

Run `gobatt list` to find a capability. Install a matching code battery with `gobatt add`.
Read its recipe under .agents/skills/gobatt/recipes. Recipe-only entries supply instructions.
For off-catalog dependencies record correctness, maintenance, license, adoption, alternatives
and risks in your commit. Run `gobatt doctor` to review untested drift, then `gobatt check`.
