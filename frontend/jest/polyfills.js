/**
 * Exécuté (setupFiles) après le setup de jest-expo : réinstalle fetch, Request, Response,
 * Headers, URL, streams, TextEncoder… natifs de Node, sauvegardés par jest/environment.js.
 * Indispensable pour que msw/node intercepte les requêtes de src/api/client.ts.
 */
const saved = globalThis.__NODE_WEB_GLOBALS__ || {};
for (const [name, value] of Object.entries(saved)) {
  Object.defineProperty(globalThis, name, {
    value,
    writable: true,
    configurable: true,
    enumerable: true,
  });
}
