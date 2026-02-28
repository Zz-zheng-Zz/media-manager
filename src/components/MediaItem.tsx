import React, { useState } from 'react';
import { motion } from 'framer-motion';
import { MediaFile } from '../types/media';
import { cn } from '@/lib/utils';

interface MediaItemProps {
  media: MediaFile;
  onDownload: (media: MediaFile) => void;
  onDelete: (id: string) => void;
  formatFileSize: (bytes: number) => string;
  formatDate: (dateString: string) => string;
}

export const MediaItem: React.FC<MediaItemProps> = ({
  media,
  onDownload,
  onDelete,
  formatFileSize,
  formatDate
}) => {
  const [showDetails, setShowDetails] = useState(false);
  const [isHovered, setIsHovered] = useState(false);

  const isVideo = media.type.startsWith('video/');

  // 修复展示bug：确保视频缩略图始终有默认值
  const thumbnailUrl = media.thumbnailUrl || (media.url.includes('data:image/') ? media.url : `https://space.coze.cn/api/coze_space/gen_image?image_size=landscape_16_9&prompt=Video%20thumbnail%20placeholder&sign=8f7dc158d231e34ee58cf68119c61936`);

  return (
    <motion.div
      layout
      initial={{ opacity: 0, scale: 0.95 }}
      animate={{ opacity: 1, scale: 1 }}
      exit={{ opacity: 0, scale: 0.95 }}
      transition={{ duration: 0.3 }}
      className="group relative rounded-xl overflow-hidden bg-white dark:bg-gray-800 shadow-md hover:shadow-lg transition-all"
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
    >
      {/* 媒体预览 */}
      <div className="relative aspect-video overflow-hidden bg-gray-100 dark:bg-gray-900">
        {isVideo ? (
          <div className="relative w-full h-full">
            {/* 视频缩略图 */}
            <img
              src={thumbnailUrl}
              alt={`${media.name} thumbnail`}
              className="h-full w-full object-cover"
            />
            {/* 播放按钮覆盖层 */}
            <div className="absolute inset-0 flex items-center justify-center bg-black/20 opacity-0 group-hover:opacity-100 transition-opacity">
              <div className="flex h-16 w-16 items-center justify-center rounded-full bg-primary/90 text-white">
                <i className="fa-solid fa-play"></i>
              </div>
            </div>
          </div>
        ) : (
          <img
            src={media.url}
            alt={media.name}
            className="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
          />
        )}
      </div>

      {/* 媒体信息 */}
      <div className="p-3">
        <h4 className="truncate text-sm font-medium text-gray-800 dark:text-gray-200">{media.name}</h4>
        
        {/* 详细信息 */}
        {(showDetails || isHovered) && (
          <motion.div
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: 'auto' }}
            exit={{ opacity: 0, height: 0 }}
            className="mt-2 space-y-1 text-xs text-gray-500 dark:text-gray-400"
          >
            <div className="flex justify-between">
              <span>{isVideo ? '视频' : '图片'}</span>
              <span>{formatFileSize(media.size)}</span>
            </div>
            <div className="flex justify-between">
              <span>上传时间</span>
              <span>{formatDate(media.uploadedAt)}</span>
            </div>
          </motion.div>
        )}

        {/* 操作按钮 */}
        <motion.div
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: isHovered ? 1 : 0, y: isHovered ? 0 : 10 }}
          transition={{ duration: 0.2 }}
          className={`mt-2 flex justify-between ${!showDetails && !isHovered && 'absolute bottom-0 right-0 m-2'}`}
        >
          <button
            className="rounded-full bg-gray-200 p-2 text-gray-600 hover:bg-gray-300 transition-colors dark:bg-gray-700 dark:text-gray-300 dark:hover:bg-gray-600"
            onClick={() => setShowDetails(!showDetails)}
            aria-label={showDetails ? '隐藏详情' : '显示详情'}
          >
            <i className={showDetails ? "fa-solid fa-chevron-down" : "fa-solid fa-chevron-up"}></i>
          </button>
          
          <button
            className="rounded-full bg-blue-500 p-2 text-white hover:bg-blue-600 transition-colors"
            onClick={() => onDownload(media)}
            aria-label="下载文件"
          >
            <i className="fa-solid fa-download"></i>
          </button>
          
          <button
            className="rounded-full bg-red-500 p-2 text-white hover:bg-red-600 transition-colors"
            onClick={() => onDelete(media.id)}
            aria-label="删除文件"
          >
            <i className="fa-solid fa-trash"></i>
          </button>
        </motion.div>
      </div>
    </motion.div>
  );
};