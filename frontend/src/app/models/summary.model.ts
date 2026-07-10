// TypeScript interfaces — define the shape of data in your app.
// Gives you compile-time type safety and IDE autocomplete.

// Matches what FastAPI returns from POST /summarize
export interface SummaryResponse {
  filename: string;
  style: string;
  summary: string;
}

// The three summary styles the backend supports
export type SummaryStyle = 'brief' | 'bullets' | 'detailed';

// Represents one option in the style selector
export interface StyleOption {
  value: SummaryStyle;
  label: string;
  description: string;
}

export interface ChatMessage {
  role: 'user' | 'assistant';
  content: string;
}
