import { z } from 'zod'

import { AuthSingleton } from './Auth'

const ErrorResponseSchema = z.object({
  code: z.string(),
  details: z.unknown().optional(),
})

export class BackendError extends Error {
  public readonly status: number
  public readonly code: string
  public readonly details?: unknown
  public readonly referenz?: string | undefined

  constructor(
    status: number,
    code: string,
    details?: unknown,
    referenz?: string,
  ) {
    let errorMessage = `BackendError: ${code}`

    if (details !== undefined) {
      const detailMessage =
        typeof details === 'string' ? details : JSON.stringify(details)
      errorMessage += ` - ${detailMessage}`
    }

    super(errorMessage)
    this.status = status
    this.code = code
    this.details = details
    this.referenz = referenz
  }
}

export class ResponseBodyError extends Error {}

/** No usable answer: `keine-verbindung` for a failed fetch, `keine-antwort` for the time limit; the latter may be booked. */
export class VerbindungsFehler extends Error {
  public readonly art: 'keine-verbindung' | 'keine-antwort'

  constructor(art: VerbindungsFehler['art'], options?: ErrorOptions) {
    super(`VerbindungsFehler: ${art}`, options)
    this.art = art
  }
}

/** The booking may have succeeded although no usable answer arrived. */
export function istAusgangUnklar(error: unknown): boolean {
  return (
    error instanceof VerbindungsFehler ||
    error instanceof ResponseBodyError ||
    (error instanceof BackendError && error.status >= 500)
  )
}

/** Rejected before the server looks up the idempotency key, so it says nothing about an earlier attempt. */
export function istVorDerPruefungAbgewiesen(error: unknown): boolean {
  return (
    error instanceof BackendError &&
    ([401, 403, 429].includes(error.status) || error.code.startsWith('kasse_'))
  )
}

const ZEITLIMIT_MS = 10_000

// Admin calls such as the TSE setup and the export may take longer.
// auth/set-password stays out: a lost answer may have used up the one-time password.
function hatZeitlimit(endpoint: string): boolean {
  return (
    endpoint === 'health' ||
    endpoint === 'auth/login' ||
    endpoint.startsWith('service/') ||
    endpoint.startsWith('serviceleitung/')
  )
}

// TokenGetter abstracts token retrieval so Backend can be unit-tested with a test double.
interface TokenGetter {
  getToken(): string | null
}

function formatIssuePath(path: readonly PropertyKey[]): string {
  if (path.length === 0) {
    return '<root>'
  }

  let out = ''
  for (const segment of path) {
    if (typeof segment === 'number') {
      out += `[${segment.toString()}]`
      continue
    }

    const key = String(segment)
    out += out === '' ? key : `.${key}`
  }

  return out
}

function formatSchemaIssues(error: z.ZodError): string {
  return error.issues
    .map((issue) => `${formatIssuePath(issue.path)} (${issue.code})`)
    .join(', ')
}

function parseJsonSafely(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

export interface DownloadResult {
  blob: Blob
  filename: string
}

export interface BackendClient {
  post<TResponse>(
    endpoint: string,
    body: unknown,
    responseSchema?: z.ZodType<TResponse>,
  ): Promise<TResponse>
  download(endpoint: string, body: unknown): Promise<DownloadResult>
}

function parseFilename(contentDisposition: string | null): string {
  if (!contentDisposition) {
    return 'download'
  }
  const match = /filename="?([^"]+)"?/.exec(contentDisposition)
  return match?.[1] ?? 'download'
}

export class Backend implements BackendClient {
  private readonly baseUrl: string
  private readonly tokenGetter: TokenGetter

  constructor(baseUrl: string, tokenGetter: TokenGetter) {
    this.baseUrl = baseUrl
    this.tokenGetter = tokenGetter
  }

  // `lesen` runs inside the time limit: a body can hang like the headers.
  private async request<T>(
    endpoint: string,
    body: unknown,
    lesen: (response: Response) => Promise<T>,
  ): Promise<T> {
    const token = this.tokenGetter.getToken()
    const abbruch = new AbortController()
    const zeitlimit = hatZeitlimit(endpoint)
      ? setTimeout(() => {
          abbruch.abort()
        }, ZEITLIMIT_MS)
      : undefined

    try {
      const response = await fetch(`${this.baseUrl}/${endpoint}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
        },
        body: JSON.stringify(body),
        signal: abbruch.signal,
      })
      await this.throwIfNotOk(response)
      return await lesen(response)
    } catch (error: unknown) {
      if (error instanceof BackendError) throw error
      if (abbruch.signal.aborted) {
        throw new VerbindungsFehler('keine-antwort', { cause: error })
      }
      // fetch and the body readers report a lost connection as TypeError.
      if (error instanceof TypeError) {
        throw new VerbindungsFehler('keine-verbindung', { cause: error })
      }
      throw error
    } finally {
      clearTimeout(zeitlimit)
    }
  }

  private async throwIfNotOk(response: Response): Promise<void> {
    if (response.ok) {
      return
    }

    if (response.status === 401) {
      AuthSingleton.logout()
      const weiter = encodeURIComponent(window.location.pathname)
      window.location.href = `/login?abgelaufen=1&weiter=${weiter}`
      throw new BackendError(401, 'unauthorized')
    }

    const referenz = response.headers.get('X-Correlation-ID') ?? undefined
    const responseText = await response.text()
    const parsedError = ErrorResponseSchema.safeParse(
      parseJsonSafely(responseText),
    )

    if (parsedError.success) {
      throw new BackendError(
        response.status,
        parsedError.data.code,
        parsedError.data.details,
        referenz,
      )
    }

    console.error(
      'Failed to parse error response:',
      parsedError.error,
      'Response text:',
      responseText,
    )
    throw new BackendError(response.status, 'unknown', responseText, referenz)
  }

  public async post<TResponse>(
    endpoint: string,
    body: unknown,
    responseSchema?: z.ZodType<TResponse>,
  ): Promise<TResponse> {
    if (!responseSchema) {
      await this.request(endpoint, body, () => Promise.resolve())
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- an endpoint without response schema answers no body
      return {} as TResponse
    }

    const inhalt = await this.request<unknown>(endpoint, body, (response) =>
      response.json(),
    )
    const { error, data } = responseSchema.safeParse(inhalt)
    if (error) {
      const issues = formatSchemaIssues(error)
      const message = `Response of ${endpoint} is invalid: ${issues}`
      console.error(message)
      throw new ResponseBodyError(message)
    }

    return data
  }

  public async download(
    endpoint: string,
    body: unknown,
  ): Promise<DownloadResult> {
    return this.request(endpoint, body, async (response) => ({
      blob: await response.blob(),
      filename: parseFilename(response.headers.get('Content-Disposition')),
    }))
  }
}

export const BackendSingleton = new Backend('/api', AuthSingleton)
