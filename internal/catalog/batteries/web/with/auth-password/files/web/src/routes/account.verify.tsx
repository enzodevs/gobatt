import { createFileRoute, Link, useLocation } from "@tanstack/react-router";
import { ErrorState, Loading } from "../components";
import { Button, buttonStyles, FormError, linkStyle } from "../controls";
import { useResendVerification, useVerifyEmail } from "../lib/account";
import { isStatus } from "../lib/api";
import { explain } from "../lib/explain";
import { useMe } from "../lib/session";
import { FocusedPage } from "../pages/focused";

// The verification mail links to /account/verify#<token>.
export const Route = createFileRoute("/account/verify")({ staticData: { public: true }, component: VerifyEmail });

function VerifyEmail() {
  const token = useLocation({ select: (l) => l.hash });
  return <Verify key={token} token={token} />;
}

function Verify({ token }: { token: string }) {
  const me = useMe();
  const verify = useVerifyEmail();
  const resend = useResendVerification();
  const refused = isStatus(verify.error, 400, 422);
  if (verify.isSuccess || ((!token || refused) && me.data?.verified))
    return (
      <FocusedPage title="Email confirmed">
        <p className="mt-2 text-sm text-muted">Nothing else to do here.</p>
        <Link to="/" className={`${buttonStyles.primary} mt-6 w-full`}>
          Continue
        </Link>
      </FocusedPage>
    );
  if (token && !refused)
    return (
      <FocusedPage title="Confirm your email">
        {/* A press, not an effect: mail scanners open links, and the token works once. */}
        <p className="mt-2 text-sm text-muted">Press the button to confirm this address is yours.</p>
        <div className="mt-6 grid gap-3">
          {verify.isError && <FormError>{explain(verify.error)}</FormError>}
          <Button pending={verify.isPending} onClick={() => verify.mutate(token)}>
            {verify.isPending ? "Confirming…" : "Confirm email"}
          </Button>
        </div>
      </FocusedPage>
    );
  return (
    <FocusedPage title={resend.isSuccess ? "Check your email" : refused ? "This link no longer works" : "Confirm your email"}>
      {!resend.isSuccess && (
        <p className="mt-2 text-sm text-muted">
          {refused ? "It expired or was already used." : "Open the link in the mail we sent you, or ask for a new one."}
        </p>
      )}
      <Resend resend={resend} />
    </FocusedPage>
  );
}

function Resend({ resend }: { resend: ReturnType<typeof useResendVerification> }) {
  const me = useMe();
  if (me.isPending) return <Loading label="Checking your account" />;
  if (me.isError) return <ErrorState error={me.error} retry={() => void me.refetch()} />;
  if (!me.data || isStatus(resend.error, 401))
    return (
      <>
        <p className="mt-2 text-sm text-muted">Sign in first, then open this page again to get a new link.</p>
        <Link to="/" className={`${linkStyle} mt-2`}>
          Sign in
        </Link>
        {/* With RequireVerifiedEmail nobody signs in unconfirmed; a reset confirms the address too. */}
        <p className="mt-4 text-sm text-muted">
          Cannot sign in?{" "}
          <Link to="/account/forgot" className={linkStyle}>
            Reset your password
          </Link>
        </p>
      </>
    );
  if (resend.isSuccess)
    return (
      <p className="mt-2 text-sm text-muted">
        We sent a link to <strong className="break-words text-ink">{me.data.email}</strong>. It works for 20 minutes. If it does not
        arrive, look in your spam folder.
      </p>
    );
  return (
    <div className="mt-6 grid gap-3">
      {isStatus(resend.error, 409) ? (
        <p role="status" className="text-sm">
          This email is already confirmed.{" "}
          <Link to="/" className={linkStyle}>
            Continue
          </Link>
        </p>
      ) : (
        <>
          {resend.isError && <FormError>{explain(resend.error)}</FormError>}
          <Button pending={resend.isPending} onClick={() => resend.mutate()}>
            {resend.isPending ? "Sending…" : "Send a new link"}
          </Button>
          <p className="break-words text-sm text-muted">It goes to {me.data.email}.</p>
        </>
      )}
    </div>
  );
}
