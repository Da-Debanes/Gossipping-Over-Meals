export type Topic = {
  id: number;
  name: string;
  description: string;
  created_by: number;
  creator_name: string;
};

export type PostSummary = {
  id: number;
  topic: number;
  name: string;
  created_by: number;
  creator_name: string;
  created_at: string;
  area: string | null;
  rating: number;
};

export type TopicPageData = {
  topic: Topic;
  posts: PostSummary[];
};
