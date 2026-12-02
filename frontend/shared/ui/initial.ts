/** One uppercase letter for the avatar, taken from the email's local part. */
export function initial(email: string): string {
  return email.trim().charAt(0).toUpperCase() || "?";
}
