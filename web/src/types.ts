export interface SearchResult {
  url: string;
  domain: string;
  title: string;
  snippet: string;
  score: number;
}

export interface SearchResponse {
  total: number;
  results: SearchResult[];
}
