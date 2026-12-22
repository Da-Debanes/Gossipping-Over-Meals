import { useEffect, useState, type ReactNode } from "react";
import { Link } from "react-router";
import type { TopicPageData } from "../types.ts";
import { useParams } from "react-router";

export function TopicDetailsPage() {
  // Route: /topics/:id/:slug?
  const params = useParams();

  const [topic, setTopic] = useState<TopicPageData | null>(null);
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
      .then((data) => setTopic(data))
      .catch((e) => {
        console.error(e);
        setErr(e);
      })
      .finally(() => setLoading(false));
  }, [params.id]);

  let content: ReactNode;
  if (loading) {
    content = <p>List of Topics loading...</p>;
  } else if (notFound) {
    content = (
      <>
        <p>
          <strong>This topic does not exist</strong>
        </p>
        <Link to="/">Back to all topics</Link>
      </>
    );
  } else if (err || topic === null) {
    content = <p> Couldn't load topics. Please try again later. </p>;
  } else {
    content = (
      <>
        <h2> {topic.topic.name} </h2>
        <h3> {topic.topic.description} </h3>
        <ul>
          {topic.posts.map((post) => (
            <>
              <strong>{post.name}</strong>
              <p>Created By: {post.creator_name}</p>
              <p>Rating (Out of 5): {post.rating}</p>
              <p>Area: {post.area}</p>
              <p>
                Created on: {new Date(post.created_at).toLocaleDateString()}
              </p>
            </>
          ))}
        </ul>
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
