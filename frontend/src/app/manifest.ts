import type { MetadataRoute } from "next";
import { shared } from "@/components/messages";
import { defaultLocale } from "@/lib/i18n";

/** Lets people add the site to their home screen. */
export default function manifest(): MetadataRoute.Manifest {
  return {
    id: "/",
    name: "SafeStep",
    short_name: "SafeStep",
    description: shared[defaultLocale].description,
    start_url: "/",
    scope: "/",
    display: "standalone",
    background_color: "#17858a",
    theme_color: "#ffffff",
    icons: [
      { src: "/icon-192.png", sizes: "192x192", type: "image/png" },
      { src: "/icon-512.png", sizes: "512x512", type: "image/png" },
      { src: "/icon-maskable.png", sizes: "512x512", type: "image/png", purpose: "maskable" },
    ],
  };
}
