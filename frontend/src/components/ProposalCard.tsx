import { ArrowDownToLine, ArrowUpFromLine, Check, CircleCheck, CircleX, X } from "lucide-react-native";
import { useState } from "react";
import { Text, View } from "react-native";

import { errorMessage } from "../api/errors";
import { useCreateMovement } from "../api/movements";
import type { MovementProposal, NewMovement } from "../api/types";
import { Badge } from "./Badge";
import { Button } from "./Button";
import { Card } from "./Card";
import { ErrorAlert } from "./ErrorAlert";
import { Icon } from "./Icon";

export interface ProposalCardProps {
  proposal: MovementProposal;
}

type Status = "pending" | "confirmed" | "cancelled";

/**
 * Proposition de mouvement de l'assistant, à confirmer (POST /movements) ou annuler.
 * Chaque carte gère son propre état et sa propre requête.
 */
export function ProposalCard({ proposal }: ProposalCardProps) {
  const [status, setStatus] = useState<Status>("pending");
  const createMovement = useCreateMovement();
  const isEntry = proposal.type === "in";

  const confirm = () => {
    const body: NewMovement = { productId: proposal.productId, type: proposal.type, quantity: proposal.quantity };
    if (proposal.comment !== undefined && proposal.comment !== "") body.comment = proposal.comment;
    createMovement.mutate(body, { onSuccess: () => setStatus("confirmed") });
  };

  return (
    <Card className="gap-3 self-stretch">
      <View className="flex-row items-start justify-between gap-3">
        <View className="flex-1 gap-1">
          <Text className="font-inter-bold text-lg text-content dark:text-content-dark">{proposal.name}</Text>
          <Text className="font-inter text-sm text-content-muted dark:text-content-muted-dark">{proposal.sku}</Text>
        </View>
        <Badge label={isEntry ? "Entrée" : "Sortie"} tone={isEntry ? "entry" : "alert"} />
      </View>

      <View className="flex-row items-center gap-2">
        <Icon icon={isEntry ? ArrowDownToLine : ArrowUpFromLine} tone={isEntry ? "entry" : "exit"} size={22} />
        <Text className="font-inter-bold text-2xl text-content dark:text-content-dark">
          {`${proposal.quantity} ${proposal.unit}`}
        </Text>
      </View>

      {proposal.comment ? (
        <Text className="font-inter text-base italic text-content dark:text-content-dark">{proposal.comment}</Text>
      ) : null}

      <Text className="font-inter text-sm text-content-muted dark:text-content-muted-dark">
        {`Stock au moment de la proposition : ${proposal.currentStock} ${proposal.unit}`}
      </Text>

      {status === "confirmed" ? (
        <View accessibilityLiveRegion="polite" className="flex-row items-center gap-2">
          <Icon icon={CircleCheck} tone="entry" size={20} />
          <Text className="font-inter-semibold text-base text-entry dark:text-entry-dark">Mouvement enregistré</Text>
        </View>
      ) : status === "cancelled" ? (
        <View accessibilityLiveRegion="polite" className="flex-row items-center gap-2">
          <Icon icon={CircleX} tone="muted" size={20} />
          <Text className="font-inter-semibold text-base text-content-muted dark:text-content-muted-dark">
            Proposition annulée
          </Text>
        </View>
      ) : (
        <>
          {createMovement.isError ? (
            <ErrorAlert title="Mouvement refusé" message={errorMessage(createMovement.error)} />
          ) : null}
          <View className="flex-row gap-3">
            <Button
              label="Annuler"
              variant="secondary"
              icon={X}
              onPress={() => setStatus("cancelled")}
              disabled={createMovement.isPending}
              className="flex-1"
            />
            <Button
              label="Confirmer"
              variant={isEntry ? "entry" : "exit"}
              icon={Check}
              onPress={confirm}
              loading={createMovement.isPending}
              className="flex-1"
            />
          </View>
        </>
      )}
    </Card>
  );
}
