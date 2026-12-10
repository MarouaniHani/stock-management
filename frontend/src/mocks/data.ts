/**
 * Base de données en mémoire utilisée par les handlers MSW (tests uniquement).
 * Les formes suivent exactement les schémas de api/openapi.yaml (Product, Movement, StockLevel).
 * resetDb() remet l'état initial ; il est appelé après chaque test par jest.setup.ts.
 */
import type { components } from "../api/schema";

export type Product = components["schemas"]["Product"];
export type Movement = components["schemas"]["Movement"];
export type StockLevel = components["schemas"]["StockLevel"];
export type AssistantChatResponse = components["schemas"]["AssistantChatResponse"];
export type MovementProposal = components["schemas"]["MovementProposal"];

/** Requête reçue par le faux serveur (pour vérifier les corps envoyés ou l'absence de requête). */
export interface RecordedRequest {
  method: string;
  path: string;
  search: string;
  body: unknown;
}

interface Db {
  products: Product[];
  movements: Movement[];
  nextProductId: number;
  nextMovementId: number;
  requests: RecordedRequest[];
  /** Réponses scriptées de POST /assistant/chat, consommées dans l'ordre. */
  assistantReplies: AssistantChatResponse[];
}

/*
 * Jeu de données initial :
 * - 1 CAB-001 « Câble RJ45 » (pièce, seuil 5)          : +20 -8  => 12, au-dessus du seuil
 * - 2 VIS-002 « Vis inox » (boîte, seuil 10)           : +3      => 3,  sous le seuil
 * - 3 GAN-003 « Gants de protection » (paire, seuil 0) : aucun   => 0,  pas d'alerte (seuil 0), supprimable
 * - 4 RUB-004 « Ruban adhésif » (rouleau, seuil 2)     : +2      => 2,  sous le seuil (égalité)
 */
function initialProducts(): Product[] {
  return [
    { id: 1, sku: "CAB-001", name: "Câble RJ45", unit: "pièce", minThreshold: 5, createdAt: "2026-01-01T08:00:00Z" },
    { id: 2, sku: "VIS-002", name: "Vis inox", unit: "boîte", minThreshold: 10, createdAt: "2026-01-02T08:00:00Z" },
    { id: 3, sku: "GAN-003", name: "Gants de protection", unit: "paire", minThreshold: 0, createdAt: "2026-01-03T08:00:00Z" },
    { id: 4, sku: "RUB-004", name: "Ruban adhésif", unit: "rouleau", minThreshold: 2, createdAt: "2026-01-04T08:00:00Z" },
  ];
}

function initialMovements(): Movement[] {
  return [
    {
      id: 1,
      productId: 1,
      type: "in",
      quantity: 20,
      date: "2026-01-10T09:00:00Z",
      comment: "Réception fournisseur",
      createdAt: "2026-01-10T09:00:00Z",
    },
    { id: 2, productId: 2, type: "in", quantity: 3, date: "2026-01-11T09:00:00Z", createdAt: "2026-01-11T09:00:00Z" },
    { id: 3, productId: 1, type: "out", quantity: 8, date: "2026-01-12T09:00:00Z", createdAt: "2026-01-12T09:00:00Z" },
    { id: 4, productId: 4, type: "in", quantity: 2, date: "2026-01-13T09:00:00Z", createdAt: "2026-01-13T09:00:00Z" },
  ];
}

function freshDb(): Db {
  return {
    products: initialProducts(),
    movements: initialMovements(),
    nextProductId: 5,
    nextMovementId: 5,
    requests: [],
    assistantReplies: [],
  };
}

let db: Db = freshDb();

export function resetDb(): void {
  db = freshDb();
}

const bySkuInsensitive = (a: { sku: string }, b: { sku: string }) => {
  const ka = a.sku.toLowerCase();
  const kb = b.sku.toLowerCase();
  return ka < kb ? -1 : ka > kb ? 1 : 0;
};

export function listProducts(): Product[] {
  return [...db.products].sort(bySkuInsensitive);
}

export function findProduct(id: number): Product | undefined {
  return db.products.find((p) => p.id === id);
}

export function skuTaken(sku: string, exceptId?: number): boolean {
  const key = sku.toLowerCase();
  return db.products.some((p) => p.sku.toLowerCase() === key && p.id !== exceptId);
}

export function addProduct(input: { sku: string; name: string; unit: string; minThreshold?: number }): Product {
  const product: Product = {
    id: db.nextProductId++,
    sku: input.sku,
    name: input.name,
    unit: input.unit,
    minThreshold: input.minThreshold ?? 0,
    createdAt: new Date().toISOString(),
  };
  db.products.push(product);
  return product;
}

export function updateProduct(
  id: number,
  patch: { name?: string; unit?: string; minThreshold?: number },
): Product | undefined {
  const product = findProduct(id);
  if (!product) {
    return undefined;
  }
  if (patch.name !== undefined) product.name = patch.name;
  if (patch.unit !== undefined) product.unit = patch.unit;
  if (patch.minThreshold !== undefined) product.minThreshold = patch.minThreshold;
  return product;
}

export function hasMovements(productId: number): boolean {
  return db.movements.some((m) => m.productId === productId);
}

export function deleteProduct(id: number): boolean {
  const before = db.products.length;
  db.products = db.products.filter((p) => p.id !== id);
  return db.products.length !== before;
}

/** Du plus récent au plus ancien par date ; à date égale, du plus grand id au plus petit. */
export function listMovements(productId?: number): Movement[] {
  return db.movements
    .filter((m) => productId === undefined || m.productId === productId)
    .sort((a, b) => {
      const da = Date.parse(a.date);
      const dbb = Date.parse(b.date);
      if (da !== dbb) return dbb - da;
      return b.id - a.id;
    });
}

export function addMovement(input: {
  productId: number;
  type: "in" | "out";
  quantity: number;
  comment?: string;
  date?: string;
}): Movement {
  const now = new Date().toISOString();
  const movement: Movement = {
    id: db.nextMovementId++,
    productId: input.productId,
    type: input.type,
    quantity: input.quantity,
    date: input.date ?? now,
    createdAt: now,
  };
  if (input.comment !== undefined) {
    movement.comment = input.comment;
  }
  db.movements.push(movement);
  return movement;
}

export function quantityOf(productId: number): number {
  return db.movements
    .filter((m) => m.productId === productId)
    .reduce((sum, m) => sum + (m.type === "in" ? m.quantity : -m.quantity), 0);
}

function toStockLevel(p: Product): StockLevel {
  const quantity = quantityOf(p.id);
  return {
    productId: p.id,
    sku: p.sku,
    name: p.name,
    unit: p.unit,
    minThreshold: p.minThreshold,
    quantity,
    belowThreshold: p.minThreshold > 0 && quantity <= p.minThreshold,
  };
}

export function listStock(): StockLevel[] {
  return listProducts().map(toStockLevel);
}

export function listAlerts(): StockLevel[] {
  return listStock().filter((s) => s.belowThreshold);
}

export function recordRequest(request: RecordedRequest): void {
  db.requests.push(request);
}

/** Requêtes reçues depuis le dernier resetDb(), filtrables par méthode et chemin exact. */
export function getRequests(method?: string, path?: string): RecordedRequest[] {
  return db.requests.filter(
    (r) => (method === undefined || r.method === method) && (path === undefined || r.path === path),
  );
}

/** Réponse par défaut de POST /assistant/chat quand aucune réponse n'est prévue. */
export const DEFAULT_ASSISTANT_REPLY: AssistantChatResponse = {
  reply: "Bonjour, je suis l'assistant du dépôt.",
  proposals: [],
};

/** Prévoit les prochaines réponses de POST /assistant/chat (dans l'ordre). */
export function queueAssistantReply(...replies: AssistantChatResponse[]): void {
  db.assistantReplies.push(...replies);
}

/** Réponse suivante de l'assistant (ou la réponse par défaut). */
export function nextAssistantReply(): AssistantChatResponse {
  return db.assistantReplies.shift() ?? DEFAULT_ASSISTANT_REPLY;
}
