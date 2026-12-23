import { useEffect, useState, type ReactNode } from "react";
import { Link, useParams } from "react-router";
import type { TopicPageData } from "../types.ts";

export function TopicDetailsPage() {
  // Route: /topics/:id/:slug?
  const params = useParams();

  const [data, setData] = useState<TopicPageData | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [err, setErr] = useState<Error | null>(null);
  const [notFound, setNotFound] = useState<boolean>(false);

  useEffect(() => {
    fetch(`http://localhost:8000/topics/${params.id}/posts`)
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
    content = <p>Topic loading...</p>;
  } else if (notFound) {
    content = (
      <>
        <p>
          <strong>This topic does not exist</strong>
        </p>
        <Link to="/">Back to all topics</Link>
      </>
    );
  } else if (err || data === null) {
    content = <p> Couldn't load topic. Please try again later. </p>;
  } else {
    let posts: ReactNode;
    if (data.posts.length === 0) {
      posts = <p>No reviews yet. Be the first to make one!</p>;
    } else {
      posts = (
        <ul>
          {data.posts.map((post) => (
            <li key={post.id}>
              <Link to={`/posts/${post.id}`}>
                {" "}
                <strong>{post.name}</strong>
              </Link>
              <p>Created By: {post.creator_name}</p>
              <p>Rating (Out of 5): {post.rating}</p>
              {post.area && <p>Area: {post.area}</p>}
              <p>
                Created on: {new Date(post.created_at).toLocaleDateString()}
              </p>
            </li>
          ))}
        </ul>
      );
    }

    content = (
      <>
        <h2> {data.topic.name} </h2>
        <h3> {data.topic.description} </h3>
        {posts}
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
