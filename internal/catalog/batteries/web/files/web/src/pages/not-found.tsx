import { Link } from "@tanstack/react-router";
import { Notice } from "../components";

export function NotFound() {
  return (
    <Notice title="Page not found">
      <Link to="/" className="font-medium text-accent underline underline-offset-4">
        Back to your workspaces
      </Link>
    </Notice>
  );
}
