import type { ReactNode } from "react";

/** An error block for form submissions; the API's own message goes here. */
export function FormError({ children }: { children: ReactNode }) {
  if (!children) {
    return null;
  }

  return (
    <p className="text-sm text-danger" role="alert">
      {children}
    </p>
  );
}
