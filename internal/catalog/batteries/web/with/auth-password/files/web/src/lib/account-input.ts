// The API's own rules (minLength 12; 1024 bytes when hashed), checked before
// asking it. The server stays the authority.
export function passwordProblem(password: string): string | undefined {
  if (Array.from(password).length < 12) return "Use at least 12 characters.";
  if (new TextEncoder().encode(password).length > 1024) return "Use a shorter password.";
}

export function emailProblem(email: string): string | undefined {
  if (!/^[^\s@]+@[^\s@]+$/.test(email)) return "Enter an email address, like name@example.com.";
}
