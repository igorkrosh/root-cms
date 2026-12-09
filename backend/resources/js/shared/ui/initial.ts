/** One uppercase letter for an avatar, taken from the email's local part. */
export function initial(email: string): string {
    return email.trim().charAt(0).toUpperCase() || '?';
}
