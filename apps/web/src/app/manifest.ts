import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "Agentfic — Finanças Domésticas",
    short_name: "Agentfic",
    description: "Gestão financeira familiar com agente especialista.",
    start_url: "/inicio",
    scope: "/",
    display: "standalone",
    background_color: "#F4F6FA",
    theme_color: "#0B2545",
    lang: "pt-BR",
    orientation: "portrait",
    icons: [
      {
        src: "/icons/icon-192.png",
        sizes: "192x192",
        type: "image/png",
      },
      {
        src: "/icons/icon-512.png",
        sizes: "512x512",
        type: "image/png",
      },
      {
        src: "/icons/icon-maskable-512.png",
        sizes: "512x512",
        type: "image/png",
        purpose: "maskable",
      },
    ],
  };
}
