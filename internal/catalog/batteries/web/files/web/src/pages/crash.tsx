import { Notice } from "../components";
import { Button } from "../controls";

/** A page threw while rendering. The details are in the browser console. */
export function Crash() {
  return (
    <main className="mx-auto max-w-4xl px-4 py-8">
      <Notice title="This page stopped working">
        <p>Reload it to try again.</p>
        <Button className="mt-4" onClick={() => window.location.reload()}>
          Reload
        </Button>
      </Notice>
    </main>
  );
}
