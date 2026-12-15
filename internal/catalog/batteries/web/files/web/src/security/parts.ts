import type { ComponentType } from "react";

/**
 * What one way of signing in adds to the security page. Every file of this
 * folder that exports a `part` shows up: the sign-in batteries put theirs here,
 * and a product adds its own, such as a badge, the same way.
 */
export type Part = {
  order: number;
  /** Whether Prove can serve one of these methods. */
  proves: (methods: string[]) => boolean;
  /** Asks for the method again, or as the second step. Call done after it worked. */
  Prove: ComponentType<{ methods: string[]; done: () => void }>;
  /** Lets the owner change it. */
  Settings?: ComponentType;
};

const files = import.meta.glob<{ part?: Part }>("./*.tsx", { eager: true });

export const parts = Object.values(files)
  .flatMap((file) => file.part ?? [])
  .sort((a, b) => a.order - b.order);
