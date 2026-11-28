export type ApiErrorBody = {
  error: {
    code: string
    message: string
  }
}

const fallback: ApiErrorBody = {
  error: {
    code: "unknown",
    message: "Something went wrong. Try again.",
  },
}

// Every Go error is {"error":{"code","message"}}. The UI shows the message the
// server wrote; it never invents its own text for a known code.
export async function readError(res: Response): Promise<ApiErrorBody> {
  try {
    const body = (await res.json()) as Partial<ApiErrorBody>
    if (body.error?.code && body.error.message) {
      return { error: { code: body.error.code, message: body.error.message } }
    }
  } catch {
    // Non-JSON body, for example an HTML page from a proxy.
  }
  return fallback
}