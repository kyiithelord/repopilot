import { createServer } from 'node:http';

export class Server {
  start() {
    return createServer(() => {});
  }
}

export function boot() {
  return new Server().start();
}
