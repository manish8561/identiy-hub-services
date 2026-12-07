import { HttpErrorResponse } from '@angular/common/http';

export function getErrorMessage(error: unknown, fallback: string): string {
  const payload = error instanceof HttpErrorResponse ? error.error : error;
  return getMessageFromPayload(payload) ?? fallback;
}

function getMessageFromPayload(payload: unknown): string | undefined {
  if (typeof payload === 'string') {
    const message = payload.trim();
    if (!message) {
      return undefined;
    }

    try {
      return getMessageFromPayload(JSON.parse(message)) ?? message;
    } catch {
      return message;
    }
  }

  if (payload instanceof Error) {
    return payload.message.trim() || undefined;
  }

  if (Array.isArray(payload)) {
    const messages = payload
      .map(getMessageFromPayload)
      .filter((message): message is string => Boolean(message));
    return messages.length ? messages.join('. ') : undefined;
  }

  if (!isRecord(payload)) {
    return undefined;
  }

  for (const key of ['message', 'error', 'detail', 'title', 'errors']) {
    const message = getMessageFromPayload(payload[key]);
    if (message) {
      return message;
    }
  }

  return undefined;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}
