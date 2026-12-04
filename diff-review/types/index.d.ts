export type Review = { block: string; outbox: string }

declare module 'claude-code' {
  interface PluginState {
    'diff-review': { review: Shaped<Review | null> }
  }
}
