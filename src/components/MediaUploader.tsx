import React, { useRef, useState, useContext } from 'react';
import { motion } from 'framer-motion';
import { toast } from 'sonner';
import { cn } from '@/lib/utils';
import { AuthContext } from '@/contexts/authContext';
import { AuthPrompt } from './AuthPrompt';

interface MediaUploaderProps {
  onUpload: (file: File) => Promise<boolean>;
  disabled?: boolean;
}

export const MediaUploader: React.FC<MediaUploaderProps> = ({ 
  onUpload, 
  disabled = false 
}) => {
  const { isUploadAuthenticated, setUploadAuthenticated } = useContext(AuthContext);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [uploadingFile, setUploadingFile] = useState<string | null>(null);
  const [showAuthPrompt, setShowAuthPrompt] = useState(false);

  // 处理文件选择
  const handleFileSelect = async (files: FileList | null) => {
    if (!files || files.length === 0) return;

    for (let i = 0; i < files.length; i++) {
      const file = files[i];
      setUploadingFile(file.name);
      const success = await onUpload(file);
      if (!success) break;
    }
    
    setUploadingFile(null);
    
    // 重置文件输入，以便可以再次选择相同的文件
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  // 处理拖拽事件
  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(true);
  };

  const handleDragLeave = () => {
    setIsDragging(false);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    
    if (!isUploadAuthenticated) {
      setShowAuthPrompt(true);
      return;
    }
    
    handleFileSelect(e.dataTransfer.files);
  };

  // 触发文件选择对话框
  const triggerFileSelect = () => {
    if (disabled) {
      toast.error('当前无法上传文件');
      return;
    }
    
    if (!isUploadAuthenticated) {
      setShowAuthPrompt(true);
      return;
    }
    
    fileInputRef.current?.click();
  };

  // 处理认证成功
  const handleAuthenticate = () => {
    setUploadAuthenticated(true);
    setShowAuthPrompt(false);
  };

  return (
    <div className="relative">
      <div 
        className={cn(
          'relative group cursor-pointer rounded-xl border-2 border-dashed transition-all duration-300 overflow-hidden',
          'flex flex-col items-center justify-center p-8 text-center',
          isDragging 
            ? 'border-primary bg-primary/5' 
            : 'border-gray-300 dark:border-gray-700 hover:border-primary/70 hover:bg-primary/5',
          disabled && 'opacity-50 cursor-not-allowed',
          !isUploadAuthenticated && 'opacity-80'
        )}
        onClick={triggerFileSelect}
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
      >
        <input
          ref={fileInputRef}
          type="file"
          accept="image/*,video/*"
          multiple
          className="hidden"
          onChange={(e) => handleFileSelect(e.target.files)}
          disabled={disabled || !isUploadAuthenticated}
        />
        
        <motion.div
          initial={{ scale: 1 }}
          animate={{ scale: isDragging ? 1.1 : 1 }}
          transition={{ duration: 0.3 }}
          className="mb-4"
        >
          <i className="fa-solid fa-cloud-arrow-up text-4xl text-gray-500 dark:text-gray-400 group-hover:text-primary transition-colors"></i>
        </motion.div>
        
        <h3 className="mb-2 text-lg font-semibold text-gray-800 dark:text-gray-200">
          上传照片或视频
        </h3>
        
        <p className="mb-4 text-sm text-gray-500 dark:text-gray-400">
          拖放文件到此处，或点击选择文件<br/>
          支持 JPG, PNG, GIF, MP4 等格式，视频文件不超过1GB<br/>
          文件将安全存储在您的火山引擎ECS服务器上
        </p>
        
        <motion.button
          whileHover={{ scale: 1.05 }}
          whileTap={{ scale: 0.95 }}
          className="rounded-lg bg-primary px-6 py-2 text-white shadow-md hover:bg-primary/90 transition-colors"
          type="button"
          disabled={disabled}
        >
          {!isUploadAuthenticated ? '点击进行上传验证' : '选择文件'}
        </motion.button>
        
        {uploadingFile && (
          <motion.div
            initial={{ opacity: 0, y: -10 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -10 }}
            className="mt-4 flex items-center gap-2 text-sm text-gray-600 dark:text-gray-400"
          >
            <i className="fa-solid fa-spinner fa-spin"></i>
            <span>正在上传: {uploadingFile}</span>
          </motion.div>
        )}
        
        {/* 装饰元素 */}
        <motion.div 
          className="absolute -bottom-20 -right-20 h-40 w-40 rounded-full bg-primary/5"
          animate={{ 
            scale: [1, 1.2, 1],
            opacity: [0.5, 0.3, 0.5]
          }}
          transition={{ 
            repeat: Infinity, 
            duration: 8,
            ease: "easeInOut"
          }}
        />
      </div>
      
      {/* 认证弹窗 */}
      {showAuthPrompt && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm">
          <AuthPrompt 
            actionType="upload" 
            onAuthenticate={handleAuthenticate}
            onClose={() => setShowAuthPrompt(false)}
          />
        </div>
      )}
    </div>
  );
};