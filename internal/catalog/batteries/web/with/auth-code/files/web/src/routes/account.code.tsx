import { createFileRoute, Link, useLocation } from "@tanstack/react-router";
import { Button, buttonStyles, FormError } from "../controls";
import { isStatus } from "../lib/api";
import { explain } from "../lib/explain";
import { useLinkSignIn } from "../lib/sign-in-code";
import { FocusedPage } from "../pages/focused";

// The sign-in mail links to /account/code#<token>.
export const Route = createFileRoute("/account/code")({ staticData: { public: true }, component: OpenLink });

function OpenLink() {
  const token = useLocation({ select: (l) => l.hash });
  return <SignIn key={token} token={token} />;
}

function SignIn({ token }: { token: string }) {
  const signIn = useLinkSignIn();
  if (signIn.isSuccess)
    return (
      <FocusedPage title="You are signed in">
        <p className="mt-2 break-words text-sm text-muted">As {signIn.data.email}.</p>
        <Link to="/" className={`${buttonStyles.primary} mt-6 w-full`}>
          Continue
        </Link>
      </FocusedPage>
    );
  if (!token || isStatus(signIn.error, 401, 422))
    return (
      <FocusedPage title={token ? "This link no longer works" : "This link is incomplete"}>
        <p className="mt-2 text-sm text-muted">
          {token ? "It expired or was already used. A link works once, and only for a short time." : "Open it again from the mail."}
        </p>
        <Link to="/" className={`${buttonStyles.primary} mt-6 w-full`}>
          Ask for a new one
        </Link>
      </FocusedPage>
    );
  return (
    <FocusedPage title="Sign in">
      {/* A press, not an effect: mail scanners open links, and the token works once. */}
      <p className="mt-2 text-sm text-muted">Press the button to sign in on this device.</p>
      <div className="mt-6 grid gap-3">
        {signIn.isError && <FormError>{explain(signIn.error)}</FormError>}
        <Button pending={signIn.isPending} onClick={() => signIn.mutate(token)}>
          {signIn.isPending ? "Signing in…" : "Sign in"}
        </Button>
      </div>
    </FocusedPage>
  );
}
