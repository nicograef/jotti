// userName ist der eingefrorene Username, name der live aufgelöste Klarname.
export function formatServicekraft(userName: string, name: string): string {
  return name ? `${userName} (${name})` : userName
}
