import { useEffect } from "react";

/** The product's name: the header and every browser tab title use it. Keep web/index.html's title equal. */
export const APP_NAME = "App";

/** Names the browser tab after the page, so tabs, history and screen readers tell pages apart. */
export function usePageTitle(title: string) {
  useEffect(() => {
    document.title = title === APP_NAME ? title : `${title} · ${APP_NAME}`;
  }, [title]);
}
