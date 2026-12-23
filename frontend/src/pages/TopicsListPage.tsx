import { type ReactNode } from "react";
import { Link } from "react-router";
import type { Topic } from "../types.ts";
import { topicURL } from "../urls.ts";
import { useFetch } from "../api.ts";

export function TopicsListPage() {
  const { data, loading, err } = useFetch<Topic[]>("/topics");

  let content: ReactNode;
  if (loading) {
    content = <p>List of Topics loading...</p>;
  } else if (err || data === null) {
    content = <p> Couldn't load topics. Please try again later. </p>;
  } else if (data.length === 0) {
    content = <p> No topics yet. Be the first to make one! </p>;
  } else {
    content = (
      <ul>
        {data.map((t) => (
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
