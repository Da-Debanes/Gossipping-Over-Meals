import { useEffect, useState, type ReactNode } from "react";
import { Link, useParams } from "react-router";
import type { PostPageData } from "../types.ts";

export function PostDetailsPage() {
  // Route: /posts/:id
  const params = useParams();

  const [data, setData] = useState<PostPageData | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [err, setErr] = useState<Error | null>(null);
  const [notFound, setNotFound] = useState<boolean>(false);

  useEffect(() => {
    fetch(`http://localhost:8000/posts/${params.id}/comments`)
      .then((response) => {
        if (response.status === 404 || response.status === 400) {
          setNotFound(true);
          throw new Error();
        }
        if (!response.ok) {
          throw new Error("response not ok " + response.status);
        }
        return response.json();
      })
      .then((data) => setData(data))
      .catch((e) => {
        console.error(e);
        setErr(e);
      })
      .finally(() => setLoading(false));
  }, [params.id]);

  let content: ReactNode;

  if (loading) {
    content = <p>Post loading...</p>;
  } else if (notFound) {
    content = (
      <>
        <p>
          <strong>This post does not exist</strong>
        </p>
        <Link to="/">Back to all topics</Link>
      </>
    );
  } else if (err || data === null) {
    content = <p> Couldn't load post. Please try again later. </p>;
  } else {
    const post = (
      <div>
        <h2>{data.post.name}</h2>
        <p>Rating (Out of 5): {data.post.rating}</p>
        {data.post.area && <p>Area: {data.post.area}</p>}
        {data.post.maps_link && (
          <p>
            <a
              href={data.post.maps_link}
              target="_blank"
              rel="noopener noreferrer"
            >
              Open in Google Maps
            </a>
          </p>
        )}
        {data.post.menu_link && (
          <p>
            <a
              href={data.post.menu_link}
              target="_blank"
              rel="noopener noreferrer"
            >
              Show Menu
            </a>
          </p>
        )}
        <p>{data.post.review}</p>
        <p>
          Created by {data.post.creator_name} on:{" "}
          {new Date(data.post.created_at).toLocaleDateString()}
        </p>
        {data.post.updated_at && (
          <p>
            Updated on: {new Date(data.post.updated_at).toLocaleDateString()}
          </p>
        )}
        <Link to={`/topics/${data.post.topic}`}> Back to original topic </Link>
      </div>
    );

    let comments: ReactNode;
    if (data.comments.length === 0) {
      comments = <p>No comments yet. Be the first to make one!</p>;
    } else {
      comments = (
        <ul>
          {data.comments.map((comment) => (
            <li key={comment.id}>
              <p>{comment.content}</p>
              <p>
                Created By: {comment.creator_name} on:{" "}
                {new Date(comment.created_at).toLocaleDateString()}
              </p>
              {comment.updated_at && (
                <p>
                  Updated on:{" "}
                  {new Date(comment.updated_at).toLocaleDateString()}
                </p>
              )}
            </li>
          ))}
        </ul>
      );
    }

    content = (
      <>
        {post}
        <hr />
        {comments}
        <Link to="/">Back to all topics</Link>
      </>
    );
  }

  return (
    <>
      <h1>Gossipping Over Meals</h1>
      {content}
    </>
  );
}
