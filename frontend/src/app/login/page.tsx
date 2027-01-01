import { headers } from "next/headers";
import { Suspense } from "react";
import { getUser } from "@/lib/user";

async function Account() {
  const user = await getUser((await headers()).get("cookie"));
  if (!user) {
    // A plain link: this leaves the app for Google, so the browser must do a full navigation.
    return <a href="/api/auth/google/login">Sign in with Google</a>;
  }
  return (
    <>
      <p>
        Signed in as {user.name} ({user.email})
      </p>
      <form action="/api/auth/logout" method="post">
        <button type="submit">Sign out</button>
      </form>
    </>
  );
}

export default function Login() {
  return (
    <>
      <h1>Account</h1>
      <Suspense fallback={<p>Loading...</p>}>
        <Account />
      </Suspense>
    </>
  );
}
