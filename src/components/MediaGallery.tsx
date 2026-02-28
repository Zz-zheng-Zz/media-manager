import React, { useState, useContext } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import { MediaFile, MediaType } from '../types/media';
import { MediaItem } from './MediaItem';
import { cn } from '@/lib/utils';
import { AuthContext } from '@/contexts/authContext';
import { AuthPrompt } from './AuthPrompt';

interface MediaGalleryProps {
  mediaFiles: MediaFile[];
  isLoading: boolean;
  onDownload: (media: MediaFile) => void;
  onDelete: (id: string) => void;
  formatFileSize: (bytes: number) => string;
  formatDate: (dateString: string) => string;
  sectionTitle?: string;
  mediaType: 'image' | 'video';
}

export const MediaGallery: React.FC<MediaGalleryProps> = ({
  mediaFiles,
  isLoading,
  onDownload,
  onDelete,
  formatFileSize,
  formatDate,
  sectionTitle,
  mediaType
}) => {
  const { 
    isDownloadAuthenticated, 
    isDeleteAuthenticated,
    setDownloadAuthenticated,
    setDeleteAuthenticated 
  } = useContext(AuthContext);
  
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [showAuthPrompt, setShowAuthPrompt] = useState(false);
  const [currentAuthAction, setCurrentAuthAction] = useState<'download' | 'delete'>('download');
  const [currentMedia, setCurrentMedia] = useState<MediaFile | null>(null);

  // 视图模式切换
  const viewOptions: { id: 'grid' | 'list'; icon: string }[] = [
    { id: 'grid', icon: 'fa-th-large' },
    { id: 'list', icon: 'fa-list' }
  ];

  // 处理下载
  const handleDownload = (media: MediaFile) => {
    if (isDownloadAuthenticated) {
      onDownload(media);
    } else {
      setCurrentAuthAction('download');
      setCurrentMedia(media);
      setShowAuthPrompt(true);
    }
  };

  // 处理删除
  const handleDelete = (id: string) => {
    if (isDeleteAuthenticated) {
      // 显示确认对话框
      if (window.confirm('确定要删除这个文件吗？')) {
        onDelete(id);
      }
    } else {
      setCurrentAuthAction('delete');
      setShowAuthPrompt(true);
    }
  };

  // 处理认证成功
  const handleAuthenticate = () => {
    if (currentAuthAction === 'download') {
      setDownloadAuthenticated(true);
      // 如果有当前媒体文件，则执行下载
      if (currentMedia) {
        onDownload(currentMedia);
        setCurrentMedia(null);
      }
    } else {
      setDeleteAuthenticated(true);
    }
    setShowAuthPrompt(false);
  };

  if (isLoading) {
    return (
      <div className="flex h-full w-full flex-col items-center justify-center p-8 text-gray-500">
        <i className="fa-solid fa-spinner fa-spin text-4xl"></i>
        <p className="mt-4">加载中...</p>
      </div>
    );
  }

  if (mediaFiles.length === 0) {
    return (
      <div className="rounded-xl bg-white p-8 text-center shadow-md dark:bg-gray-800">
        <motion.div
          initial={{ scale: 0.8, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 text-gray-400 dark:bg-gray-700"
        >
          {mediaType === 'video' ? (
            <i className="fa-solid fa-video text-2xl"></i>
          ) : (
            <i className="fa-solid fa-image text-2xl"></i>
          )}
        </motion.div>
        <h3 className="mb-2 text-lg font-medium text-gray-800 dark:text-gray-200">
          {sectionTitle || (mediaType === 'video' ? '暂无视频文件' : '暂无图片文件')}
        </h3>
        <p className="text-sm text-gray-500 dark:text-gray-400">
          {mediaType === 'video' 
            ? '上传您的第一个视频文件，开始构建您的视频库' 
            : '上传您的第一张图片，开始创建您的照片集'}
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* 视图控制栏 */}
      <div className="flex items-center justify-between mb-6">
        <div>
          <span className="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-primary/10 text-primary">
            {mediaType === 'image' ? (
              <>
                <i className="fa-solid fa-image mr-1"></i>
                照片文件
              </>
            ) : (
              <>
                <i className="fa-solid fa-video mr-1"></i>
                视频文件
              </>
            )}
          </span>
        </div>

        <div className="flex items-center gap-2">
          <span className="text-sm text-gray-500 dark:text-gray-400">视图：</span>
          <div className="inline-flex rounded-md border border-gray-300 dark:border-gray-700">
            {viewOptions.map((option) => (
              <button
                key={option.id}
                onClick={() => setViewMode(option.id)}
                className={cn(
                  'flex h-9 w-9 items-center justify-center text-sm transition-colors',
                  viewMode === option.id
                    ? 'bg-primary text-white'
                    : 'text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-800'
                )}
                aria-label={`${option.id === 'grid' ? '网格' : '列表'}视图`}
              >
                <i className={`fa-solid ${option.icon}`}></i>
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* 媒体文件列表 */}
      <AnimatePresence>
        {viewMode === 'grid' ? (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            {mediaFiles.map((media) => (
              <MediaItem
                key={media.id}
                media={media}
                onDownload={handleDownload}
                onDelete={handleDelete}
                formatFileSize={formatFileSize}
                formatDate={formatDate}
              />
            ))}
          </div>
        ) : (
          <div className="space-y-4">
            {mediaFiles.map((media) => (
              <motion.div
                key={media.id}
                layout
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -10 }}
                className="flex flex-wrap items-center gap-4 rounded-lg border border-gray-200 bg-white p-4 shadow-sm transition-all hover:shadow-md dark:border-gray-700 dark:bg-gray-800"
              >
                <div className="h-20 w-32 flex-shrink-0 overflow-hidden rounded-md bg-gray-100 dark:bg-gray-900">
                  {media.type.startsWith('video/') ? (
                    <div className="relative h-full w-full">
                      {media.thumbnailUrl && (
                    <img
                      src={media.thumbnailUrl || (media.url.includes('data:image/') ? media.url : `https://space.coze.cn/api/coze_space/gen_image?image_size=landscape_16_9&prompt=Video%20thumbnail%20placeholder&sign=8f7dc158d231e34ee58cf68119c61936`)}
                      alt={`${media.name} thumbnail`}
                          className="h-full w-full object-cover"
                        />
                      )}
                      <div className="absolute inset-0 flex items-center justify-center bg-black/20">
                        <div className="flex h-8 w-8 items-center justify-center rounded-full bg-primary/90 text-white">
                          <i className="fa-solid fa-play text-xs"></i>
                        </div>
                      </div>
                    </div>
                  ) : (
                    <img
                      src={media.url}
                      alt={media.name}
                      className="h-full w-full object-cover"
                    />
                  )}
                </div>
                
                <div className="flex-1 min-w-0">
                  <h4 className="truncate text-sm font-medium text-gray-800 dark:text-gray-200">{media.name}</h4>
                  <div className="mt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-gray-500 dark:text-gray-400">
                    <span>{media.type.startsWith('video/') ? '视频' : '图片'}</span>
                    <span>{formatFileSize(media.size)}</span>
                    <span>{formatDate(media.uploadedAt)}</span>
                  </div>
                </div>
                
                <div className="flex items-center gap-2">
                  <button
                    className="rounded-full bg-blue-500 p-2 text-white hover:bg-blue-600 transition-colors"
                    onClick={() => handleDownload(media)}
                    aria-label="下载文件"
                  >
                    <i className="fa-solid fa-download"></i>
                  </button>
                   
                  <button
                    className="rounded-full bg-red-500 p-2 text-white hover:bg-red-600 transition-colors"
                    onClick={() => handleDelete(media.id)}
                    aria-label="删除文件"
                  >
                    <i className="fa-solid fa-trash"></i>
                  </button>
                </div>
              </motion.div>
            ))}
          </div>
        )}
      </AnimatePresence>
      
      {/* 文件统计信息 */}
      <div className="rounded-lg bg-gray-50 p-4 text-sm text-gray-600 dark:bg-gray-800 dark:text-gray-400">
        <p>共 {mediaFiles.length} 个{mediaType === 'image' ? '照片' : '视频'}文件，存储于火山引擎ECS服务器</p>
      </div>
      
      {/* 认证弹窗 */}
      {showAuthPrompt && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm">
          <AuthPrompt 
            actionType={currentAuthAction} 
            onAuthenticate={handleAuthenticate}
            onClose={() => setShowAuthPrompt(false)}
          />
        </div>
      )}
    </div>
  );
};