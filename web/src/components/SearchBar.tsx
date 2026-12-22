import { useState, type FormEvent } from "react";
import { Button, Group, TextInput } from "@mantine/core";

interface Props {
  onSearch: (query: string) => void;
  loading: boolean;
}

export function SearchBar({ onSearch, loading }: Props) {
  const [input, setInput] = useState("");

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    const trimmed = input.trim();
    if (trimmed) onSearch(trimmed);
  };

  return (
    <form onSubmit={handleSubmit}>
      <Group gap="sm" mb="lg">
        <TextInput
          flex={1}
          size="md"
          value={input}
          onChange={(e) => setInput(e.currentTarget.value)}
          placeholder="Search crawled pages"
        />
        <Button type="submit" size="md" loading={loading}>
          Search
        </Button>
      </Group>
    </form>
  );
}
