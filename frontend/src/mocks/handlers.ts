/**
 * Handlers MSW qui imitent l'API Go (api/openapi.yaml), sur la même base URL que src/api/client.ts.
 * L'état vit dans ./data (réinitialisé après chaque test).
 */
import { http, HttpResponse } from "msw";

import {
  addMovement,
  addProduct,
  deleteProduct,
  findProduct,
  hasMovements,
  listAlerts,
  listMovements,
  listProducts,
  listStock,
  nextAssistantReply,
  quantityOf,
  recordRequest,
  skuTaken,
  updateProduct,
} from "./data";

export const API_URL: string = process.env.EXPO_PUBLIC_API_URL ?? "http://localhost:8080";

/** URL complète d'un chemin de l'API (ex. apiUrl("/stock")). */
export const apiUrl = (path: string): string => `${API_URL}${path}`;

type Json = Record<string, unknown>;

const error = (status: number, message: string) => HttpResponse.json({ error: message }, { status });

async function readBody(request: Request): Promise<unknown> {
  const text = await request.text();
  if (text === "") return undefined;
  try {
    return JSON.parse(text) as unknown;
  } catch {
    return Symbol.for("malformed");
  }
}

async function record(request: Request): Promise<unknown> {
  const url = new URL(request.url);
  const body = request.method === "GET" || request.method === "DELETE" ? undefined : await readBody(request.clone());
  recordRequest({ method: request.method, path: url.pathname, search: url.search, body });
  return body;
}

const isObject = (v: unknown): v is Json => typeof v === "object" && v !== null && !Array.isArray(v);
const isInt = (v: unknown): v is number => typeof v === "number" && Number.isInteger(v);

function parseId(raw: string | readonly string[] | undefined): number | null {
  const value = Array.isArray(raw) ? raw[0] : raw;
  if (typeof value !== "string" || !/^-?\d+$/.test(value)) return null;
  return Number(value);
}

function unknownKeys(body: Json, allowed: string[]): boolean {
  return Object.keys(body).some((k) => !allowed.includes(k));
}

function validText(v: unknown, max: number): v is string {
  return typeof v === "string" && v.trim().length >= 1 && v.trim().length <= max;
}

function validThreshold(v: unknown): v is number {
  return isInt(v) && v >= 0 && v <= 2147483647;
}

export const handlers = [
  http.get(apiUrl("/stock"), async ({ request }) => {
    await record(request);
    return HttpResponse.json(listStock());
  }),

  http.get(apiUrl("/stock/alerts"), async ({ request }) => {
    await record(request);
    return HttpResponse.json(listAlerts());
  }),

  http.get(apiUrl("/products"), async ({ request }) => {
    await record(request);
    return HttpResponse.json(listProducts());
  }),

  http.post(apiUrl("/products"), async ({ request }) => {
    const body = await record(request);
    if (!isObject(body) || unknownKeys(body, ["sku", "name", "unit", "minThreshold"])) {
      return error(400, "données invalides");
    }
    const { sku, name, unit, minThreshold } = body;
    if (!validText(sku, 50) || !validText(name, 200) || !validText(unit, 20)) {
      return error(400, "données invalides");
    }
    if (minThreshold !== undefined && !validThreshold(minThreshold)) {
      return error(400, "données invalides");
    }
    if (skuTaken(sku.trim())) {
      return error(409, "SKU déjà utilisé");
    }
    const product = addProduct({
      sku: sku.trim(),
      name: name.trim(),
      unit: unit.trim(),
      minThreshold: minThreshold as number | undefined,
    });
    return HttpResponse.json(product, { status: 201, headers: { Location: `/products/${product.id}` } });
  }),

  http.get(apiUrl("/products/:id"), async ({ request, params }) => {
    await record(request);
    const id = parseId(params.id);
    if (id === null) return error(400, "id invalide");
    const product = findProduct(id);
    if (!product) return error(404, "produit introuvable");
    return HttpResponse.json(product);
  }),

  http.patch(apiUrl("/products/:id"), async ({ request, params }) => {
    const body = await record(request);
    const id = parseId(params.id);
    if (id === null) return error(400, "id invalide");
    if (!isObject(body) || Object.keys(body).length === 0 || unknownKeys(body, ["name", "unit", "minThreshold"])) {
      return error(400, "données invalides");
    }
    const { name, unit, minThreshold } = body;
    if (
      (name !== undefined && !validText(name, 200)) ||
      (unit !== undefined && !validText(unit, 20)) ||
      (minThreshold !== undefined && !validThreshold(minThreshold))
    ) {
      return error(400, "données invalides");
    }
    const product = updateProduct(id, {
      name: typeof name === "string" ? name.trim() : undefined,
      unit: typeof unit === "string" ? unit.trim() : undefined,
      minThreshold: minThreshold as number | undefined,
    });
    if (!product) return error(404, "produit introuvable");
    return HttpResponse.json(product);
  }),

  http.delete(apiUrl("/products/:id"), async ({ request, params }) => {
    await record(request);
    const id = parseId(params.id);
    if (id === null) return error(400, "id invalide");
    if (!findProduct(id)) return error(404, "produit introuvable");
    if (hasMovements(id)) return error(409, "le produit a des mouvements de stock");
    deleteProduct(id);
    return new HttpResponse(null, { status: 204 });
  }),

  http.get(apiUrl("/movements"), async ({ request }) => {
    await record(request);
    const url = new URL(request.url);
    if (!url.searchParams.has("productId")) {
      return HttpResponse.json(listMovements());
    }
    const productId = parseId(url.searchParams.get("productId") ?? "");
    if (productId === null) return error(400, "productId invalide");
    return HttpResponse.json(listMovements(productId));
  }),

  http.post(apiUrl("/movements"), async ({ request }) => {
    const body = await record(request);
    if (!isObject(body) || unknownKeys(body, ["productId", "type", "quantity", "date", "comment"])) {
      return error(400, "données invalides");
    }
    const { productId, type, quantity, date, comment } = body;
    if (
      !isInt(productId) ||
      (type !== "in" && type !== "out") ||
      !isInt(quantity) ||
      quantity < 1 ||
      quantity > 1000000000 ||
      (date !== undefined && typeof date !== "string") ||
      (comment !== undefined && (typeof comment !== "string" || comment.trim().length > 500))
    ) {
      return error(400, "données invalides");
    }
    if (!findProduct(productId)) return error(404, "produit introuvable");
    if (type === "out" && quantity > quantityOf(productId)) {
      return error(409, "stock insuffisant");
    }
    const trimmed = typeof comment === "string" ? comment.trim() : undefined;
    const movement = addMovement({
      productId,
      type,
      quantity,
      date: date as string | undefined,
      comment: trimmed === "" ? undefined : trimmed,
    });
    return HttpResponse.json(movement, { status: 201 });
  }),

  // POST /assistant/chat : valide le corps comme le serveur (AssistantChatRequest), puis renvoie
  // la prochaine réponse prévue par queueAssistantReply (ou la réponse par défaut).
  http.post(apiUrl("/assistant/chat"), async ({ request }) => {
    const body = await record(request);
    if (!isObject(body) || unknownKeys(body, ["messages"])) return error(400, "données invalides");
    const { messages } = body;
    if (!Array.isArray(messages) || messages.length < 1 || messages.length > 50) {
      return error(400, "données invalides");
    }
    const valid = messages.every(
      (m: unknown) =>
        isObject(m) &&
        !unknownKeys(m, ["role", "content"]) &&
        (m.role === "user" || m.role === "assistant") &&
        validText(m.content, 4000) &&
        !(m.content as string).includes("\u0000"),
    );
    if (!valid || (messages[messages.length - 1] as Json).role !== "user") {
      return error(400, "données invalides");
    }
    return HttpResponse.json(nextAssistantReply());
  }),
];
