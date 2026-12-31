import type { StarlightRouteData } from "@astrojs/starlight/route-data";

type HeadConfig = NonNullable<StarlightRouteData["head"]>;

/** Size of the Open Graph images `scripts/gen-og.sh` writes to `public/og/`. */
export const OG_IMAGE_SIZE = { width: 1200, height: 630 } as const;

/** Absolute URL of a page's social card: `public/og/<slug>.png` on the configured site. */
export function ogImageUrl(site: URL | undefined, slug: string): string {
  return new URL(`/og/${slug}.png`, site).href;
}

/**
 * The `<head>` tags that point a link preview at one page's Open Graph image.
 * `twitter:card` is not among them: Starlight and the landing layout emit it.
 */
export function ogImageTags(image: string, alt: string): HeadConfig {
  return [
    { tag: "meta", attrs: { property: "og:image", content: image } },
    {
      tag: "meta",
      attrs: { property: "og:image:width", content: String(OG_IMAGE_SIZE.width) },
    },
    {
      tag: "meta",
      attrs: { property: "og:image:height", content: String(OG_IMAGE_SIZE.height) },
    },
    { tag: "meta", attrs: { property: "og:image:alt", content: alt } },
    { tag: "meta", attrs: { name: "twitter:image", content: image } },
  ];
}
