import { type ReactNode } from "react";
import { Link, useParams } from "react-router";
import type { TopicPageData } from "../types.ts";
import { APIError, useFetch } from "../api.ts";
import {
  Alert,
  Button,
  Card,
  CardActionArea,
  CardContent,
  Chip,
  CircularProgress,
  Container,
  Divider,
  Rating,
  Stack,
  Typography,
} from "@mui/material";

export function TopicDetailsPage() {
  // Route: /topics/:id/:slug?
  const params = useParams();

  const { data, loading, err } = useFetch<TopicPageData>(
    `/topics/${params.id}/posts`,
  );

  let content: ReactNode;

  let backToTopics = (
    <Button component={Link} to="/" variant="text">
      Back to all topics
    </Button>
  );

  if (loading) {
    content = <CircularProgress />;
  } else if (
    err instanceof APIError &&
    (err.code === "TOPIC_NOT_FOUND" || err.code === "INVALID_ID")
  ) {
    content = (
      <>
        <Alert severity="error">This topic does not exist.</Alert>
        {backToTopics}
      </>
    );
  } else if (err || data === null) {
    content = (
      <Alert severity="error">
        Couldn't load topics. Please try again later.
      </Alert>
    );
  } else {
    let posts: ReactNode;
    if (data.posts.length === 0) {
      posts = (
        <Alert severity="info">No reviews yet. Be the first to make one!</Alert>
      );
    } else {
      posts = (
        <Stack spacing={2}>
          {data.posts.map((post) => (
            <Card key={post.id}>
              <CardActionArea component={Link} to={`/posts/${post.id}`}>
                <CardContent>
                  <strong>{post.name}</strong>
                  <Typography variant="body2">
                    By: {post.creator_name}
                  </Typography>
                  <Rating readOnly value={post.rating} />
                  {post.area && <Chip label={post.area} />}
                  <Typography variant="body2">
                    Created on: {new Date(post.created_at).toLocaleDateString()}
                  </Typography>
                </CardContent>
              </CardActionArea>
            </Card>
          ))}
        </Stack>
      );
    }
    content = (
      <>
        <Typography variant="h3"> {data.topic.name} </Typography>
        <Typography variant="h4"> {data.topic.description} </Typography>
        <Divider />
        {posts}
        {backToTopics}
      </>
    );
  }

  return (
    <Container>
      <Typography variant="h2">Gossipping Over Meals</Typography>
      {content}
    </Container>
  );
}
