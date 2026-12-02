# Extract text from an uploaded file

Construct one `extract.New()` at startup and pass it to the service that handles uploads. Read the file from the `blobs` bucket inside a background job, never in the request: extraction can take a minute. `Extract` returns the normalized `Text`, the page count and `Spans` of at most 1,200 bytes with 120 bytes of overlap; every span is an exact slice of `Text` with a `page N` or `section N` location for citations.

Tika runs on an internal Docker network behind an HAProxy ingress that only accepts `PUT /tika/xml` and `GET /version` on loopback. Keep it that way in production: the parser handles hostile files.

To index the spans for search, hand them to the `retrieval` battery (`Index`). To support a new structure (headings, tables), extend `parse` and add a case to `TestStructuredSpans` that checks the byte spans stay exact and valid UTF-8.
