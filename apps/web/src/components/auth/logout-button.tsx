"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { browserApi } from "@/lib/api";

export function LogoutButton() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);

  async function onLogout() {
    setLoading(true);
    try {
      await browserApi<void>("/v1/auth/logout", { method: "POST" });
    } finally {
      router.replace("/entrar");
      router.refresh();
    }
  }

  return (
    <Button variant="outline" className="h-11" onClick={onLogout} disabled={loading}>
      {loading ? "Saindo..." : "Sair"}
    </Button>
  );
}
