# Answer from retrieved sources

Register a retrieval tool (see the `retrieval` battery when installed) that returns sources with an ID, title, location and text. After the tool step, stream one `ui.SourceDocument` per source so the client can render citations, and ask the model to cite source IDs in square brackets. Keep the stored history unchanged; if you rewrite the provider prompt to put evidence first, do it on a copy of the history for that call only.

Test an answer with sources, an empty result (the model must say it found nothing) and a source from another workspace (never returned).
