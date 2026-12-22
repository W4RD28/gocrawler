import { Anchor, Badge, Group, Mark, Paper, Text } from "@mantine/core";
import type { SearchResult } from "../types";

interface Props {
  result: SearchResult;
}

function HighlightedSnippet({ text }: { text: string }) {
  const parts = text.split(/(<mark>.*?<\/mark>)/g);

  return (
    <Text size="sm" c="dimmed" mt="xs">
      {parts.map((part, i) =>
        part.startsWith("<mark>") && part.endsWith("</mark>") ? (
          <Mark key={i}>{part.slice(6, -7)}</Mark>
        ) : (
          part
        )
      )}
    </Text>
  );
}

export function ResultCard({ result }: Props) {
  return (
    <Paper withBorder p="md" radius="md">
      <Group justify="space-between" mb={4}>
        <Text size="xs" c="dimmed">
          {result.domain}
        </Text>
        <Badge variant="light" size="sm">
          {result.score.toFixed(2)}
        </Badge>
      </Group>
      <Anchor
        href={result.url}
        target="_blank"
        rel="noreferrer"
        fw={600}
        size="lg"
      >
        {result.title || result.url}
      </Anchor>
      <HighlightedSnippet text={result.snippet} />
    </Paper>
  );
}
