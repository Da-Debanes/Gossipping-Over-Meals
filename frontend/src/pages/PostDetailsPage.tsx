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

  if (loading) {
    content = <CircularProgress />;
  } else if (
    err instanceof APIError &&
    (err.code === "POST_NOT_FOUND" || err.code === "INVALID_ID")
  ) {
    content = (
      <>
        <Alert severity="error">This post does not exist.</Alert>
      </>
    );
  } else if (err || data === null) {
    content = (
      <Alert severity="error">
        Couldn't load post. Please try again later.
      </Alert>
    );
  } else {
    const post = (
      <Stack spacing={1}>
        <Typography variant="h4">{data.post.name}</Typography>

        <Stack direction="row" spacing={2}>
          <Rating readOnly value={data.post.rating} />
          {data.post.area && <Chip label={data.post.area} />}
        </Stack>

        <Stack direction="row" spacing={2}>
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
        </Stack>

        <Typography variant="body1">{data.post.review}</Typography>
        <Typography variant="body2" sx={{ color: "text.secondary" }}>
          By {data.post.creator_name} on:{" "}
          {new Date(data.post.created_at).toLocaleDateString()}
        </Typography>
        {data.post.updated_at && (
          <Typography variant="body2" sx={{ color: "text.secondary" }}>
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
      </Stack>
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
                <Typography variant="body2" sx={{ color: "text.secondary" }}>
                  By: {comment.creator_name} on:{" "}
                  {new Date(comment.created_at).toLocaleDateString()}
                </Typography>
                {comment.updated_at && (
                  <Typography variant="body2" sx={{ color: "text.secondary" }}>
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
      <Stack spacing={2}>
        {post}
        <Divider sx={{ my: 2 }} />
        {comments}
      </Stack>
    );
  }

  return content;
}
