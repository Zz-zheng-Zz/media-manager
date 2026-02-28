import { useState, useEffect } from 'react';
import { MediaFile, MediaType } from '../types/media';
import { toast } from 'sonner';

// 配置API基础URL - 在生产环境中应改为您的ECS服务器公网IP
const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/media';
const MAX_FILE_SIZE = 1 * 1024 * 1024 * 1024; // 1GB

export function useMediaManager() {
  const [mediaFiles, setMediaFiles] = useState<MediaFile[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  // 从API加载媒体文件
  useEffect(() => {
    loadMediaFiles();
  }, []);

  const loadMediaFiles = async () => {
    try {
      setIsLoading(true);
      const response = await fetch(`${API_BASE_URL}/`);
      if (!response.ok) {
        throw new Error('Failed to load media files');
      }
      const files = await response.json() as MediaFile[];
      setMediaFiles(files);
    } catch (error) {
      // 在API不可用时，尝试从localStorage加载作为后备
      try {
        const storedFiles = localStorage.getItem('media_files_backup');
        if (storedFiles) {
          const parsedFiles = JSON.parse(storedFiles) as MediaFile[];
          setMediaFiles(parsedFiles.filter(file => 
            file.id && file.name && file.url && file.type && file.uploadedAt
          ));
          toast.info('使用本地缓存数据，无法同步到服务器');
        }
      } catch (localError) {
        toast.error('加载媒体文件失败');
        console.error('Failed to load media files:', error);
      }
    } finally {
      setIsLoading(false);
    }
  };

  // 处理文件上传
  const handleUpload = async (file: File) => {
    // 检查文件大小
    if (file.size > MAX_FILE_SIZE) {
      toast.error('文件大小不能超过1GB');
      return false;
    }

    // 检查文件类型
    const isImage = file.type.startsWith('image/');
    const isVideo = file.type.startsWith('video/');
    
    if (!isImage && !isVideo) {
      toast.error('只支持图片和视频文件');
      return false;
    }

    try {
      setIsLoading(true);
      
      const formData = new FormData();
      formData.append('file', file);
      
      const response = await fetch(`${API_BASE_URL}/upload`, {
        method: 'POST',
        body: formData
      });
      
      if (!response.ok) {
        throw new Error('Failed to upload file');
      }
      
      await loadMediaFiles(); // 重新加载文件列表
      toast.success(`成功上传 ${file.name}`);
      return true;
    } catch (error) {
      toast.error('上传文件失败，请检查服务器连接');
      console.error('Failed to upload file:', error);
      
      // 尝试降级到本地存储
      try {
        await handleLocalUpload(file);
        return true;
      } catch (localError) {
        toast.error('本地存储也失败');
        return false;
      }
    } finally {
      setIsLoading(false);
    }
  };

  // 降级方案：将文件存储在本地
  const handleLocalUpload = async (file: File): Promise<void> => {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = async (event) => {
        if (event.target?.result) {
          const url = event.target.result as string;
          
          // 为视频文件获取缩略图
          let thumbnailUrl: string | undefined;
          if (file.type.startsWith('video/')) {
            thumbnailUrl = 'https://space.coze.cn/api/coze_space/gen_image?image_size=landscape_16_9&prompt=Video%20thumbnail%20placeholder&sign=8f7dc158d231e34ee58cf68119c61936';
          }
          
          const newMediaFile: MediaFile = {
            id: Date.now().toString(),
            name: file.name,
            type: file.type,
            size: file.size,
            url,
            thumbnailUrl: thumbnailUrl || undefined,
            uploadedAt: new Date().toISOString()
          };
          
          const updatedFiles = [...mediaFiles, newMediaFile];
          setMediaFiles(updatedFiles);
          
          // 保存到localStorage作为备份
          try {
            localStorage.setItem('media_files_backup', JSON.stringify(updatedFiles));
            toast.success(`已保存到本地: ${file.name}`);
            resolve();
          } catch (error) {
            reject(error);
          }
        } else {
          reject(new Error('Failed to read file'));
        }
      };
      
      reader.onerror = () => reject(new Error('File read error'));
      reader.readAsDataURL(file);
    });
  };

  // 下载媒体文件
  const downloadMedia = async (media: MediaFile) => {
    try {
      // 直接通过API下载文件
      window.open(`${API_BASE_URL}/file/${media.id}`, '_blank');
      toast.success(`正在下载 ${media.name}`);
    } catch (error) {
      // 降级到使用本地存储的URL
      try {
        const link = document.createElement('a');
        link.href = media.url;
        link.download = media.name;
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        toast.success(`从本地下载 ${media.name}`);
      } catch (localError) {
        toast.error('下载文件失败');
        console.error('Failed to download media:', error);
      }
    }
  };

  // 删除媒体文件
  const deleteMedia = async (id: string) => {
    try {
      const response = await fetch(`${API_BASE_URL}/${id}`, {
        method: 'DELETE'
      });
      
      if (!response.ok) {
        throw new Error('Failed to delete file');
      }
      
      await loadMediaFiles(); // 重新加载文件列表
      toast.success('文件已删除');
    } catch (error) {
      // 降级到本地删除
      try {
        const updatedFiles = mediaFiles.filter(file => file.id !== id);
        setMediaFiles(updatedFiles);
        
        // 更新本地存储
        localStorage.setItem('media_files_backup', JSON.stringify(updatedFiles));
        toast.success('已从本地删除文件');
      } catch (localError) {
        toast.error('删除文件失败');
        console.error('Failed to delete media:', error);
      }
    }
  };

  // 分离视频和照片文件
  const imageFiles = mediaFiles.filter(file => file.type.startsWith('image/'));
  const videoFiles = mediaFiles.filter(file => file.type.startsWith('video/'));

  // 格式化文件大小
  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  // 格式化日期
  const formatDate = (dateString: string): string => {
    const date = new Date(dateString);
    return new Intl.DateTimeFormat('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    }).format(date);
  };

  // 根据类型过滤媒体文件
  const getFilteredMedia = (filter: MediaType) => {
    if (filter === 'all') return mediaFiles;
    if (filter === 'image') return imageFiles;
    if (filter === 'video') return videoFiles;
    return mediaFiles;
  };

  return {
    allMedia: mediaFiles,
    imageFiles,
    videoFiles,
    isLoading,
    handleUpload,
    downloadMedia,
    deleteMedia,
    getFilteredMedia,
    formatFileSize,
    formatDate
  };
}