/**
 * Environnement Jest = celui de jest-expo (natif), plus une copie des API Web natives de Node.
 *
 * jest-expo charge `expo/src/winter`, qui remplace `fetch` (et URL, structuredClone…) par
 * les implémentations Expo ; sous Jest, `expo/fetch` est un bouchon qui ne fait aucune requête,
 * donc msw/node ne voit rien passer. On conserve ici les versions natives de Node (undici),
 * que jest/polyfills.js réinstalle après le setup de jest-expo.
 */
const { TestEnvironment: ExpoNativeEnvironment } = require("jest-expo/src/preset/nativeEnvironment");

const NODE_WEB_GLOBALS = [
  "fetch",
  "Request",
  "Response",
  "Headers",
  "FormData",
  "Blob",
  "File",
  "URL",
  "URLSearchParams",
  "AbortController",
  "AbortSignal",
  "Event",
  "EventTarget",
  "MessageChannel",
  "MessagePort",
  "MessageEvent",
  "BroadcastChannel",
  "ReadableStream",
  "WritableStream",
  "TransformStream",
  "TextEncoder",
  "TextDecoder",
  "TextEncoderStream",
  "TextDecoderStream",
  "WebSocket",
  "structuredClone",
];

class StockTestEnvironment extends ExpoNativeEnvironment {
  constructor(config, context) {
    super(config, context);
    const saved = {};
    for (const name of NODE_WEB_GLOBALS) {
      if (globalThis[name] !== undefined) {
        saved[name] = globalThis[name];
      }
    }
    Object.defineProperty(this.global, "__NODE_WEB_GLOBALS__", { value: saved, enumerable: false });
  }
}

module.exports = StockTestEnvironment;
module.exports.TestEnvironment = StockTestEnvironment;
