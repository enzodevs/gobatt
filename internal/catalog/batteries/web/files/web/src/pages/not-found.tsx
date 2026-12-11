import { Link } from "@tanstack/react-router";
import { Notice } from "../components";
import { linkStyle } from "../controls";
import { usePageTitle } from "../lib/title";

export function NotFound() {
  usePageTitle("Page not found");
  return (
    <Notice title="Page not found">
      <Link to="/" className={linkStyle}>
        Back to your workspaces
      </Link>
    </Notice>
  );
}
