import { SendHorizontal, Sparkles } from "lucide-react-native";
import { useCallback, useRef, useState, type ComponentRef } from "react";
import {
  FlatList,
  KeyboardAvoidingView,
  Platform,
  TextInput,
  View,
  type TextInputKeyPressEvent,
} from "react-native";

import { useAssistantChat } from "../api/assistant";
import { errorMessage } from "../api/errors";
import type { AssistantMessage, AssistantRole, MovementProposal } from "../api/types";
import {
  AnimatedPressable,
  ChatBubble,
  EmptyState,
  ErrorAlert,
  Icon,
  ProposalCard,
  ScreenContainer,
  TypingIndicator,
} from "../components";
import { useThemeColors } from "../theme/colors";

/** Élément du fil de discussion (état local, perdu en quittant l'écran). */
type ThreadItem =
  | { id: number; kind: "message"; role: AssistantRole; content: string; /** requête en échec : exclu de l'historique */ failed?: boolean }
  | { id: number; kind: "proposal"; proposal: MovementProposal }
  | { id: number; kind: "error"; message: string };

const MAX_LENGTH = 4000;
const MAX_HISTORY = 50;
/** Longueur max d'un contenu de l'historique (contrat : AssistantMessage.content maxLength 4000). */
const MAX_HISTORY_CONTENT_LENGTH = 4000;
const ELLIPSIS = "…";

/**
 * Tronque un texte à `max` points de code au plus, « … » compris.
 * Compte en points de code (Array.from) pour ne pas couper une paire de substitution.
 */
export function truncateContent(text: string, max: number = MAX_HISTORY_CONTENT_LENGTH): string {
  const codePoints = Array.from(text);
  if (codePoints.length <= max) return text;
  return codePoints.slice(0, max - 1).join("") + ELLIPSIS;
}

/** Historique envoyé à l'API : uniquement les messages texte user/assistant (ni propositions, ni erreurs). */
function toHistory(items: ThreadItem[]): AssistantMessage[] {
  const messages: AssistantMessage[] = [];
  for (const item of items) {
    if (item.kind !== "message" || item.failed) continue;
    // Seules les réponses de l'assistant peuvent dépasser la limite (la saisie est bornée par maxLength).
    const content = item.role === "assistant" ? truncateContent(item.content) : item.content;
    messages.push({ role: item.role, content });
  }
  // Le contrat limite à 50 messages ; on garde les plus récents en commençant par un message utilisateur.
  let recent = messages.slice(-MAX_HISTORY);
  while (recent.length > 1 && recent[0].role !== "user") recent = recent.slice(1);
  return recent;
}

/** Onglet Assistant : discussion avec l'assistant IA, qui peut proposer des mouvements à confirmer. */
export function AssistantScreen() {
  const colors = useThemeColors();
  const chat = useAssistantChat();
  const [items, setItems] = useState<ThreadItem[]>([]);
  const [draft, setDraft] = useState("");
  const nextId = useRef(1);
  const listRef = useRef<FlatList<ThreadItem>>(null);
  const containerRef = useRef<ComponentRef<typeof View>>(null);
  const [keyboardOffset, setKeyboardOffset] = useState(0);

  const question = draft.trim();
  const canSend = question.length > 0 && !chat.isPending;

  const newId = () => nextId.current++;

  const send = useCallback(() => {
    if (!canSend) return;
    const userItem: ThreadItem = { id: newId(), kind: "message", role: "user", content: question };
    const thread = [...items, userItem];
    setItems(thread);
    setDraft("");
    chat.mutate(
      { messages: toHistory(thread) },
      {
        onSuccess: (response) => {
          setItems((current) => [
            ...current,
            { id: newId(), kind: "message", role: "assistant", content: response.reply },
            ...response.proposals.map((proposal): ThreadItem => ({ id: newId(), kind: "proposal", proposal })),
          ]);
        },
        onError: (error) => {
          setItems((current) => [
            ...current.map((item) => (item.id === userItem.id ? { ...item, failed: true } : item)),
            { id: newId(), kind: "error", message: errorMessage(error) },
          ]);
        },
      },
    );
  }, [canSend, chat, items, question]);

  // Web : Entrée envoie, Maj+Entrée insère un retour à la ligne.
  const onKeyPress = (event: TextInputKeyPressEvent) => {
    if (Platform.OS !== "web") return;
    const native = event.nativeEvent as TextInputKeyPressEvent["nativeEvent"] & { shiftKey?: boolean };
    if (native.key === "Enter" && !native.shiftKey) {
      event.preventDefault();
      send();
    }
  };

  // Décalage du KeyboardAvoidingView = position de l'écran dans la fenêtre (sous l'en-tête des onglets).
  const measureOffset = () => {
    containerRef.current?.measureInWindow((_x: number, y: number) => {
      if (typeof y === "number" && Number.isFinite(y)) setKeyboardOffset(y);
    });
  };

  return (
    <ScreenContainer>
      <View ref={containerRef} onLayout={measureOffset} className="flex-1">
        <KeyboardAvoidingView
          className="flex-1"
          behavior={Platform.OS === "ios" ? "padding" : Platform.OS === "android" ? "height" : undefined}
          keyboardVerticalOffset={keyboardOffset}
        >
          <FlatList
            ref={listRef}
            testID="assistant-thread"
            data={items}
            keyExtractor={(item) => String(item.id)}
            contentContainerClassName="grow gap-3 p-5"
            keyboardShouldPersistTaps="handled"
            onContentSizeChange={() => listRef.current?.scrollToEnd({ animated: true })}
            ListEmptyComponent={
              <EmptyState
                icon={Sparkles}
                title="Assistant du dépôt"
                description="Posez une question sur le stock, ou demandez un mouvement : l'assistant vous le proposera, à confirmer."
              />
            }
            ListFooterComponent={chat.isPending ? <TypingIndicator /> : undefined}
            renderItem={({ item }) => {
              switch (item.kind) {
                case "message":
                  return <ChatBubble role={item.role} content={item.content} />;
                case "proposal":
                  return <ProposalCard proposal={item.proposal} />;
                case "error":
                  return <ErrorAlert title="L'assistant n'a pas pu répondre" message={item.message} />;
              }
            }}
          />

          <View className="flex-row items-end gap-3 bg-surface px-4 py-3 dark:bg-surface-dark">
            <TextInput
              value={draft}
              onChangeText={setDraft}
              onKeyPress={onKeyPress}
              placeholder="Posez votre question…"
              placeholderTextColor={colors.placeholder}
              accessibilityLabel="Votre question"
              multiline
              maxLength={MAX_LENGTH}
              className="max-h-32 min-h-touch flex-1 rounded-2xl bg-surface-muted px-4 py-3 font-inter text-base text-content dark:bg-surface-muted-dark dark:text-content-dark"
            />
            <AnimatedPressable
              accessibilityRole="button"
              accessibilityLabel="Envoyer"
              accessibilityState={{ disabled: !canSend, busy: chat.isPending }}
              disabled={!canSend}
              onPress={send}
              pressedScale={0.9}
              hitSlop={4}
              contentClassName={`min-h-touch min-w-touch items-center justify-center rounded-full bg-primary dark:bg-primary-dark ${
                canSend ? "" : "opacity-50"
              }`}
            >
              <Icon icon={SendHorizontal} tone="inverse" size={20} />
            </AnimatedPressable>
          </View>
        </KeyboardAvoidingView>
      </View>
    </ScreenContainer>
  );
}

export default AssistantScreen;
