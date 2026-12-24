import { type ReactNode } from "react";
import { Link } from "react-router";
import type { Topic } from "../types.ts";
import { topicURL } from "../urls.ts";
import { useFetch } from "../api.ts";
import {
  Alert,
  Card,
  CardActionArea,
  CardContent,
  CircularProgress,
  Container,
  Stack,
  Typography,
} from "@mui/material";

export function TopicsListPage() {
  const { data, loading, err } = useFetch<Topic[]>("/topics");

  let content: ReactNode;
  if (loading) {
    content = <CircularProgress />;
  } else if (err || data === null) {
    content = (
      <Alert severity="error">
        Couldn't load topics. Please try again later.
      </Alert>
    );
  } else if (data.length === 0) {
    content = (
      <Alert security="info"> No topics yet. Be the first to make one! </Alert>
    );
  } else {
    content = (
      <Stack spacing={2}>
        {data.map((t) => (
          <Card key={t.id}>
            <CardActionArea component={Link} to={topicURL(t)}>
              <CardContent>
                <strong> {t.name} </strong>
                <Typography variant="body1"> {t.description} </Typography>
              </CardContent>
            </CardActionArea>
          </Card>
        ))}
      </Stack>
    );
  }

  return (
    <Container>
      <Typography variant="h2">Gossipping Over Meals</Typography>
      <Typography variant="h3">Topics</Typography>
      {content}
    </Container>
  );
}
