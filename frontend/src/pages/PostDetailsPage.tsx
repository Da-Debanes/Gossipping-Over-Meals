import { type ReactNode } from "react";
import { Link, useParams } from "react-router";
import type { PostPageData } from "../types.ts";
import { APIError, useFetch } from "../api.ts";
import {
  Alert,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Container,
  Divider,
  Rating,
  Stack,
  Typography,
} from "@mui/material";

export function PostDetailsPage() {
  // Route: /posts/:id
  const params = useParams();

  const { data, loading, err } = useFetch<PostPageData>(
    `/posts/${params.id}/comments`,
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
    (err.code === "POST_NOT_FOUND" || err.code === "INVALID_ID")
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
    const post = (
      <div>
        <h2>{data.post.name}</h2>
        <Rating readOnly value={data.post.rating} />
        {data.post.area && <Chip label={data.post.area} />}
        {data.post.maps_link && (
          <Button
            href={data.post.maps_link}
            variant="text"
            target="_blank"
            rel="noopener noreferrer"
          >
            Open in Google Maps
          </Button>
        )}
        {data.post.menu_link && (
          <Button
            href={data.post.menu_link}
            variant="text"
            target="_blank"
            rel="noopener noreferrer"
          >
            Show Menu
          </Button>
        )}
        <Typography variant="body1">{data.post.review}</Typography>
        <Typography variant="body2">
          By {data.post.creator_name} on:{" "}
          {new Date(data.post.created_at).toLocaleDateString()}
        </Typography>
        {data.post.updated_at && (
          <Typography variant="body2">
            Updated on: {new Date(data.post.updated_at).toLocaleDateString()}
          </Typography>
        )}
        <Button
          component={Link}
          to={`/topics/${data.post.topic}`}
          variant="text"
        >
          Back to original topic
        </Button>
      </div>
    );

    let comments: ReactNode;
    if (data.comments.length === 0) {
      comments = (
        <Alert severity="info">
          No comments yet. Be the first to make one!
        </Alert>
      );
    } else {
      comments = (
        <Stack spacing={2}>
          {data.comments.map((comment) => (
            <Card key={comment.id}>
              <CardContent>
                <Typography variant="body1">{comment.content}</Typography>
                <Typography variant="body2">
                  By: {comment.creator_name} on: {""}
                  {new Date(comment.created_at).toLocaleDateString()}
                </Typography>
                {comment.updated_at && (
                  <Typography variant="body2">
                    Updated on:{" "}
                    {new Date(comment.updated_at).toLocaleDateString()}
                  </Typography>
                )}
              </CardContent>
            </Card>
          ))}
        </Stack>
      );
    }

    content = (
      <>
        {post}
        <Divider sx={{ my: 2 }} />
        {comments}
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
