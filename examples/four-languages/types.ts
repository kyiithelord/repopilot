import type { IncomingMessage } from 'node:http';

export interface RequestContext {
  request: IncomingMessage;
}

export function route(context: RequestContext): string {
  return context.request.url ?? '/';
}
