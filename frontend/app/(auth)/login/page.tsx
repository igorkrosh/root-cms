import type { Metadata } from "next";

import Login from "@/views/auth/login";

export const metadata: Metadata = {
  title: "Sign in — Root CMS Admin",
};

export default function LoginPage() {
  return <Login />;
}
