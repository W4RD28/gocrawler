import { useState } from "react";
import { Alert, Container, Group, Stack, Text, Title } from "@mantine/core";
import { SearchBar } from "./components/SearchBar";
import { ResultCard } from "./components/ResultCard";
import type { SearchResponse, SearchResult } from "./types";
import { ThemeToggle } from "./components/ThemeToggle";

const API_BASE = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export default function App() {
  const [results, setResults] = useState<SearchResult[]>([]);
  const [total, setTotal] = useState<number | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSearch = async (query: string) => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch(
        `${API_BASE}/api/search?q=${encodeURIComponent(query)}`
      );
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const data: SearchResponse = await res.json();
      setResults(data.results);
      setTotal(data.total);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Search failed");
      setResults([]);
      setTotal(null);
    } finally {
      setLoading(false);
    }
  };

  return (
    <Container size="sm" py="xl">
      <Group justify="space-between" mb="md">
        <Title order={1}>GoCrawler Search</Title>
        <ThemeToggle />
      </Group>
      <SearchBar onSearch={handleSearch} loading={loading} />

      {error && (
        <Alert color="red" mb="md" title="Search Error">
          {error}
        </Alert>
      )}

      {total !== null && !error && (
        <Text size="sm" c="dimmed" mb="sm">
          Found {total} result{total === 1 ? "" : "s"}
        </Text>
      )}

      <Stack gap="sm">
        {results.map((r) => (
          <ResultCard key={r.url} result={r} />
        ))}
      </Stack>
    </Container>
  );
}
