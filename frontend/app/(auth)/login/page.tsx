import type { Metadata } from "next";
import { Suspense } from "react";

import Login from "@/views/auth/login";

export const metadata: Metadata = {
  title: "Sign in — Root CMS Admin",
};

export default function LoginPage() {
  return (
    <Suspense>
      <Login />
    </Suspense>
  );
}
