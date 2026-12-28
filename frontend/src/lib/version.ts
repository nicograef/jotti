export const CLIENT_VERSION = __CLIENT_VERSION__

// A real release tag; pre-releases like `v1.2.3-rc1` count.
const RELEASE_MUSTER = /^v[0-9]+\.[0-9]+\.[0-9]+([.+-].*)?$/

/**
 * Dev and E2E carry `dev` (or `dev-<sha>`) on both sides, and a client must not report itself outdated
 * against an untagged server.
 */
export function istVersionsabweichung(
  clientVersion: string,
  serverVersion: string,
): boolean {
  if (
    !RELEASE_MUSTER.test(clientVersion) ||
    !RELEASE_MUSTER.test(serverVersion)
  ) {
    return false
  }
  return clientVersion !== serverVersion
}
