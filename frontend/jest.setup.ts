/**
 * Exécuté après l'installation de Jest dans chaque fichier de test (setupFilesAfterEnv).
 * Démarre le faux serveur MSW et remet l'état à zéro entre deux tests.
 */
import { resetDb } from "./src/mocks/data";
import { server } from "./src/mocks/server";

beforeAll(() => {
  server.listen({ onUnhandledFrame: "error" });
});

afterEach(() => {
  server.resetHandlers();
  resetDb();
  jest.clearAllMocks();
});

afterAll(() => {
  server.close();
});
