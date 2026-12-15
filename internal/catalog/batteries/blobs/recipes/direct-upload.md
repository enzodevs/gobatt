# Upload large files from the browser

For video, audio and anything past a few megabytes. The browser sends the file to the bucket in parts; the server only signs. `r.Uploads` does the S3 side and is nil unless `BLOB_URL` is an S3 bucket (`s3://...`), so answer 503 then.

Store one row per upload under the workspace: key, size, upload ID, part size, number of parts, content type, who, state (`sending`, `ready`). The row is the authority; the browser sends back only the row's ID.

1. **Start.** Authorize, check the size and type against the product's limits and quota, derive the key on the server (a new UUID for every attempt, never the file name), call `r.Uploads.Begin`, insert the row. If the insert fails, call `Abort`.
2. **Sign.** The browser asks for the next few part numbers. Resolve the row in the caller's workspace, then `r.Uploads.Sign(ctx, key, up, n, 15*time.Minute)`.
3. **Send.** The browser slices the file and PUTs each part, three or four at a time. Retry a failed part alone, with a newly signed URL. After a reload `r.Uploads.Sent` tells which parts arrived.
4. **Finish.** `r.Uploads.Complete` checks with the bucket that every byte arrived; `blob.ErrIncomplete` means send the rest. Then mark the row `ready` and enqueue the processing job in one transaction. `Complete` may be repeated.

```ts
const body = file.slice(part.offset, part.offset + part.size);
const res = await fetch(part.url, { method: "PUT", body });
if (!res.ok) throw new Error(`part ${part.number}: ${res.status}`);
```

A `Blob` slice has no type, so `fetch` adds no header. Do not add any: the signature covers the length.

**The page may only talk to its own server** until you allow the bucket, in `configure`. Use the host of the signed URLs:

```go
options.ContentPolicy.Pages = httpx.PagePolicy + "; connect-src 'self' https://bucket.example"
```

Vite's server does not send that policy: try the built app too.

**The bucket needs**
- CORS: the app's origins, method `PUT`, header `*`. No exposed header is needed.
- A lifecycle rule that aborts unfinished multipart uploads after a few days: abandoned parts are stored and billed, and no listing shows them.
- For S3-compatible stores, in `BLOB_URL`: `s3://bucket?endpoint=https://...&region=auto`, plus `use_path_style=true` where the store needs it. Keys come from `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`.

**Do not trust the file.** Name, type and contents are the browser's claim. Read the first bytes in the job before handing the file to a decoder, and run decoders with limits on time and memory. Serve it with a signed URL and the type you found.

Test the row's workspace check, a resumed upload and a second finish. Try once against the real bucket: CORS mistakes only show there. Run `gobatt check`.
