import { Text, View } from "react-native";

import type { AssistantRole } from "../api/types";

export interface ChatBubbleProps {
  role: AssistantRole;
  content: string;
}

/** Bulle de discussion : à droite pour l'utilisateur, à gauche pour l'assistant. */
export function ChatBubble({ role, content }: ChatBubbleProps) {
  const isUser = role === "user";
  return (
    <View
      accessible
      accessibilityLabel={`${isUser ? "Vous" : "Assistant"} : ${content}`}
      className={`max-w-[85%] rounded-2xl px-4 py-3 ${
        isUser
          ? "self-end rounded-br-md bg-primary dark:bg-primary-dark"
          : "self-start rounded-bl-md bg-surface shadow-soft dark:bg-surface-dark dark:shadow-none"
      }`}
    >
      <Text
        selectable
        className={`font-inter text-base ${
          isUser ? "text-content-inverse dark:text-background-dark" : "text-content dark:text-content-dark"
        }`}
      >
        {content}
      </Text>
    </View>
  );
}
