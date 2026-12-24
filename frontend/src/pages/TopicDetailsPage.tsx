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
        Couldn't load topic. Please try again later.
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
                  <Typography variant="h6">{post.name}</Typography>

                  <Typography variant="body2" sx={{ color: "text.secondary" }}>
                    By: {post.creator_name}
                  </Typography>

                  <Stack direction="row" spacing={2}>
                    <Rating readOnly value={post.rating} />
                    {post.area && <Chip label={post.area} />}
                  </Stack>

                  <Typography variant="body2" sx={{ color: "text.secondary" }}>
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
      <Stack spacing={2}>
        <Typography variant="h4"> {data.topic.name} </Typography>
        <Typography variant="body1"> {data.topic.description} </Typography>
        <Typography variant="body2" sx={{ color: "text.secondary" }}>
          By: {data.topic.creator_name}
        </Typography>
        <Divider sx={{ my: 1 }} />
        {posts}
      </Stack>
    );
  }

  return content;
}
