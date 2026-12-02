import { apiRequest } from "@/shared/api/client";

import type { ComponentList } from "./model";

export const contentKeys = {
  all: ["content"] as const,
  components: () => [...contentKeys.all, "components"] as const,
};

/** GET /api/v1/components */
export function fetchComponents(): Promise<ComponentList> {
  return apiRequest<ComponentList>("/v1/components");
}
