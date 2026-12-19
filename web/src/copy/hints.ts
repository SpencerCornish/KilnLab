// Wording for "What's this?" links, blocked/empty-state explanations and the /upcoming "How it works" steps.
// Owned by the contextual-help package, which defines the keys.
export interface Hint {
  /** Short text shown inline. */
  text: string
  /** Link label, e.g. "What's this?". */
  more?: string
}

export const hints: Record<string, Hint> = {}
export const howItWorks: { title: string; body: string }[] = []
