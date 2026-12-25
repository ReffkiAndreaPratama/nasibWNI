export type PublicUser = {
  id: string;
  username: string;
  displayName: string;
  avatarKey: string | null;
};

export type PostMedia = {
  storageKey: string;
  thumbKey?: string;
  width: number;
  height: number;
};

export type RepostedFrom = {
  id: string;
  body: string;
  author: PublicUser;
  media: PostMedia[];
  hashtags: string[];
};

export type FeedPost = {
  id: string;
  body: string;
  createdAt: string;
  likeCount: number;
  commentCount: number;
  repostCount?: number;
  likedByMe: boolean;
  bookmarkedByMe?: boolean;
  author: PublicUser;
  media: PostMedia[];
  hashtags: string[];
  repostedFrom?: RepostedFrom | null;
};

export type CommentItem = {
  id: string;
  body: string;
  createdAt: string;
  parentCommentId: string | null;
  user: PublicUser;
};
