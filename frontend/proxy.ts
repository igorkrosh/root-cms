import { NextResponse, type NextRequest } from "next/server";

const SESSION_COOKIE = "cms_session";

/**
 * Optimistic guard: a missing cookie cannot be a session, so the request goes
 * to the login page. A cookie proves nothing — the API and SessionGate decide.
 */
export default function proxy(request: NextRequest) {
  if (request.cookies.has(SESSION_COOKIE)) {
    return NextResponse.next();
  }

  const target = `${request.nextUrl.pathname}${request.nextUrl.search}`;
  const login = request.nextUrl.clone();
  login.pathname = "/login";
  login.search = "";

  if (target !== "/") {
    login.searchParams.set("next", target);
  }

  return NextResponse.redirect(login);
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico|healthz|login).*)"],
};
