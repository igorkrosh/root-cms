/**
 * Turns the `next` query parameter into a same-origin path. Anything absolute
 * or protocol-relative is an open redirect and falls back to the panel root.
 */
export function safeNextTarget(value: string | null): string {
  if (value && value.startsWith("/") && !value.startsWith("//")) {
    return value;
  }

  return "/";
}
