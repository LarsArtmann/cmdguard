import { defineRouteMiddleware } from "@astrojs/starlight/route-data";
import { ogImageTags, ogImageUrl } from "./components/og-image";

/**
 * Starlight route data middleware (registered as `routeMiddleware` in
 * astro.config.mjs): adds each page's Open Graph image to the `<head>` tags
 * Starlight renders, so a link preview shows the page title instead of nothing.
 * The landing page is not a Starlight route; its layout renders the same tags.
 */
export const onRequest = defineRouteMiddleware((context) => {
  const { head, id, entry, siteTitle } = context.locals.starlightRoute;
  // The 404 page has no card of its own and shares the landing page's.
  const isNotFound = id === "404";
  const alt = isNotFound
    ? `${siteTitle} — Type-safe CLI framework for Go`
    : `${entry.data.title} — ${siteTitle} documentation`;
  head.push(...ogImageTags(ogImageUrl(context.site, isNotFound ? "home" : id), alt));
});
