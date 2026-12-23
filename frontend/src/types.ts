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
  area: string;
  rating: number;
};

export type TopicPageData = {
  topic: Topic;
  posts: PostSummary[];
};

export type Post = {
  id: number;
  topic: number;
  name: string;
  created_by: number;
  creator_name: string;
  created_at: string;
  rating: number;
  review: string;
  area: string;
  maps_link: string;
  menu_link: string;
  updated_at: string | null;
};

export type Comment = {
  id: number;
  post: number;
  created_by: number;
  creator_name: string;
  content: string;
  created_at: string;
  updated_at: string | null;
};

export type PostPageData = {
  post: Post;
  comments: Comment[];
};
