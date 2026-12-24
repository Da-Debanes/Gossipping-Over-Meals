import type { Topic } from "./types.ts";

/**
 * Builds the topic urls to be readable
 * @param topic
 * @returns
 */
export function topicURL(topic: Topic): string {
  const slug = topic.name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-") // Changes all random characters to -
    .replace(/^-+|-+$/g, ""); // Trims '-' at either side of the slug

  if (slug === "") {
    return `/topics/${topic.id}`;
  }
  return `/topics/${topic.id}/${slug}`;
}
