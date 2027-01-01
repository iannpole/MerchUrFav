import { NextResponse, type NextRequest } from "next/server";
import { getUser } from "@/lib/user";

export async function proxy(request: NextRequest) {
  const user = await getUser(request.headers.get("cookie"));
  if (!user?.admin) return NextResponse.redirect(new URL("/login", request.url));
}

export const config = { matcher: "/admin/:path*" };
