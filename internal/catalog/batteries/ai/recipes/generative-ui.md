# Render a component from a tool

A display tool lets the model ask the client to render a typed component (a chart, a table, a card). Define it with `genkit.DefineTool` whose input struct is the component's props, validate the props on the server (bounded sizes, enum values, at most 64 KiB encoded) and return them unchanged as the output. The client maps the `tool-<name>` part to a component. Never let props carry HTML or URLs you did not allowlist.

Test invalid props (the tool fails and the part ends in `output-error`) and a valid render through `TestAgentStream`.
