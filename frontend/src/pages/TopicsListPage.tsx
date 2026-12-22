import { useEffect, useState, type ReactNode } from "react";
import { Link } from "react-router";
import type { Topic } from "../types.ts";
import { topicURL } from "../urls.ts";

export function TopicsListPage() {
  const [topics, setTopics] = useState<Topic[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [err, setErr] = useState<Error | null>(null);

  useEffect(() => {
    fetch("http://localhost:8000/topics")
      .then((response) => {
        if (!response.ok) {
          throw new Error("response not ok " + response.status);
        }
        return response.json();
      })
      .then((data) => setTopics(data))
      .catch((e) => {
        console.error(e);
        setErr(e);
      })
      .finally(() => setLoading(false));
  }, []);

  let content: ReactNode;
  if (loading) {
    content = <p>List of Topics loading...</p>;
  } else if (err) {
    content = <p> Couldn't load topics. Please try again later. </p>;
  } else if (topics.length === 0) {
    content = <p> No topics yet. Be the first to make one! </p>;
  } else {
    content = (
      <ul>
        {topics.map((t) => (
          <li key={t.id}>
            <Link to={topicURL(t)}>
              <strong> {t.name} </strong>
            </Link>
            <p> {t.description} </p>
          </li>
        ))}
      </ul>
    );
  }

  return (
    <>
      <h1>Gossipping Over Meals</h1>
      <h2>Topics</h2>
      {content}
    </>
  );
}
