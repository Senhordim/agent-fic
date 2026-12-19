"use client";

import { useEffect } from "react";
import { ErrorState } from "@/components/ui/error-state";

export default function AppError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <div className="px-4 py-10 md:px-6 md:py-14">
      <ErrorState
        message="Não foi possível carregar esta página. Tente novamente."
        onRetry={reset}
      />
    </div>
  );
}
