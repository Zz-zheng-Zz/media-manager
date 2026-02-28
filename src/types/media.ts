export interface MediaFile {
  id: string;
  name: string;
  type: string;
  size: number;
  url: string;
  thumbnailUrl?: string;
  uploadedAt: string;
  duration?: number; // 视频时长，单位秒
}

export type MediaType = 'image' | 'video' | 'all';