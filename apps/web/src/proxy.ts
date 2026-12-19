import { NextResponse, type NextRequest } from "next/server";

const UNSAFE_METHODS = new Set(["POST", "PUT", "PATCH", "DELETE"]);

function forbidden() {
  return NextResponse.json(
    { error: { code: "forbidden", message: "Origem não permitida." } },
    { status: 403 },
  );
}

// Mutações sob /api/* precisam ser same-origin (cookies de sessão são enviados
// pelo navegador; requisições cross-site não podem disparar escrita).
export function proxy(request: NextRequest) {
  if (!UNSAFE_METHODS.has(request.method.toUpperCase())) {
    return NextResponse.next();
  }
  const host = (
    request.headers.get("x-forwarded-host") ??
    request.headers.get("host") ??
    request.nextUrl.host
  )
    .split(",")[0]
    .trim();
  const origin = request.headers.get("origin");
  if (origin !== null) {
    try {
      if (new URL(origin).host !== host) {
        return forbidden();
      }
    } catch {
      return forbidden();
    }
  } else if (request.headers.get("sec-fetch-site") === "cross-site") {
    return forbidden();
  }
  return NextResponse.next();
}

export const config = {
  matcher: ["/api/:path*"],
};
