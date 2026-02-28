import React, { useState } from 'react';
import { motion } from 'framer-motion';
import { AuthContext } from './contexts/authContext';
import { MediaUploader } from './components/MediaUploader';
import { MediaGallery } from './components/MediaGallery';
import { useMediaManager } from './hooks/useMediaManager';
import { useTheme } from './hooks/useTheme';
import { MediaType } from './types/media';

const App: React.FC = () => {
  // 认证状态
  const [isUploadAuthenticated, setUploadAuthenticated] = useState(false);
  const [isDownloadAuthenticated, setDownloadAuthenticated] = useState(false);
  const [isDeleteAuthenticated, setDeleteAuthenticated] = useState(false);
  
  // 媒体管理器
  const {
    allMedia,
    imageFiles,
    videoFiles,
    isLoading,
    handleUpload,
    downloadMedia,
    deleteMedia,
    formatFileSize,
    formatDate
  } = useMediaManager();
  
  // 主题管理
  const { theme, toggleTheme, isDark } = useTheme();
  
  // 登出功能
  const logout = () => {
    setUploadAuthenticated(false);
    setDownloadAuthenticated(false);
    setDeleteAuthenticated(false);
  };
  
  const authContextValue = {
    isUploadAuthenticated,
    isDownloadAuthenticated,
    isDeleteAuthenticated,
    setUploadAuthenticated,
    setDownloadAuthenticated,
    setDeleteAuthenticated,
    logout
  };
  
  return (
    <AuthContext.Provider value={authContextValue}>
      <div className={`min-h-screen flex flex-col ${isDark ? 'dark bg-gray-900 text-white' : 'bg-gray-50 text-gray-900'}`}>
        {/* 顶部导航栏 */}
        <header className="sticky top-0 z-10 backdrop-blur-sm bg-white/80 border-b border-gray-200 dark:bg-gray-900/80 dark:border-gray-800">
          <div className="container mx-auto px-4 py-4 flex items-center justify-between">
            <motion.div 
              initial={{ opacity: 0, x: -20 }}
              animate={{ opacity: 1, x: 0 }}
              className="flex items-center gap-2"
            >
              <i className="fa-solid fa-photo-film text-2xl text-primary"></i>
              <h1 className="text-xl font-bold">媒体管理器</h1>
            </motion.div>
            
            <div className="flex items-center gap-4">
              {/* 认证状态指示 */}
              {(isUploadAuthenticated || isDownloadAuthenticated || isDeleteAuthenticated) && (
                <motion.div 
                  initial={{ opacity: 0, scale: 0.8 }}
                  animate={{ opacity: 1, scale: 1 }}
                  className="flex items-center gap-2 text-sm text-green-600 dark:text-green-400"
                >
                  <i className="fa-solid fa-lock"></i>
                  <span>已认证</span>
                  <button 
                    onClick={logout}
                    className="ml-2 px-2 py-1 text-xs text-gray-500 hover:text-red-500 dark:text-gray-400 dark:hover:text-red-400"
                    title="退出认证"
                  >
                    <i className="fa-solid fa-sign-out-alt"></i>
                  </button>
                </motion.div>
              )}
              
              {/* 主题切换按钮 */}
              <button
                onClick={toggleTheme}
                className="p-2 rounded-full bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-gray-800 dark:text-gray-300 dark:hover:bg-gray-700 transition-colors"
                aria-label={`切换到${theme === 'light' ? '深色' : '浅色'}模式`}
              >
                {theme === 'light' ? (
                  <i className="fa-solid fa-moon"></i>
                ) : (
                  <i className="fa-solid fa-sun"></i>
                )}
              </button>
            </div>
          </div>
        </header>
        
        {/* 主内容区域 */}
        <main className="flex-1 container mx-auto px-4 py-8">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5 }}
            className="max-w-7xl mx-auto space-y-12"
          >
            {/* 页面标题和上传区域 */}
            <section className="space-y-8">
              <div className="text-center">
                <motion.h2 
                  initial={{ opacity: 0, y: -10 }}
                  animate={{ opacity: 1, y: 0 }}
                  className="text-3xl font-bold mb-2"
                  >
                  照片和视频管理
                </motion.h2>
                <p className="text-gray-600 dark:text-gray-400 max-w-2xl mx-auto">
                  上传、查看、下载和管理您的照片和视频文件。所有文件将安全存储在您的火山引擎ECS服务器上。
                </p>
              </div>
              
              {/* 上传区域 */}
              <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: 0.2 }}
              >
                <MediaUploader onUpload={handleUpload} />
              </motion.div>
            </section>
            
            {/* 媒体统计卡片 */}
            <motion.section
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.3 }}
              className="grid grid-cols-1 md:grid-cols-3 gap-4"
            >
              <div className="bg-white rounded-xl p-6 shadow-md border border-gray-200 dark:bg-gray-800 dark:border-gray-700">
                <div className="flex items-center gap-3">
                  <div className="h-10 w-10 rounded-full bg-blue-100 flex items-center justify-center text-blue-600 dark:bg-blue-900 dark:text-blue-300">
                    <i className="fa-solid fa-file"></i>
                  </div>
                  <div>
                    <p className="text-sm text-gray-500 dark:text-gray-400">总文件数</p>
                    <p className="text-2xl font-bold">{allMedia.length}</p>
                  </div>
                </div>
              </div>
              
              <div className="bg-white rounded-xl p-6 shadow-md border border-gray-200 dark:bg-gray-800 dark:border-gray-700">
                <div className="flex items-center gap-3">
                  <div className="h-10 w-10 rounded-full bg-green-100 flex items-center justify-center text-green-600 dark:bg-green-900 dark:text-green-300">
                    <i className="fa-solid fa-image"></i>
                  </div>
                  <div>
                    <p className="text-sm text-gray-500 dark:text-gray-400">照片数量</p>
                    <p className="text-2xl font-bold">{imageFiles.length}</p>
                  </div>
                </div>
              </div>
              
              <div className="bg-white rounded-xl p-6 shadow-md border border-gray-200 dark:bg-gray-800 dark:border-gray-700">
                <div className="flex items-center gap-3">
                  <div className="h-10 w-10 rounded-full bg-purple-100 flex items-center justify-center text-purple-600 dark:bg-purple-900 dark:text-purple-300">
                    <i className="fa-solid fa-video"></i>
                  </div>
                  <div>
                    <p className="text-sm text-gray-500 dark:text-gray-400">视频数量</p>
                    <p className="text-2xl font-bold">{videoFiles.length}</p>
                  </div>
                </div>
              </div>
            </motion.section>
            
            {/* 照片区域 */}
            <motion.section
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.4 }}
            >
              <div className="mb-6 flex items-center justify-between">
                <h2 className="text-2xl font-bold flex items-center gap-2">
                  <i className="fa-solid fa-image text-green-500"></i>
                  照片
                </h2>
                <span className="text-sm px-3 py-1 rounded-full bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300">
                  {imageFiles.length} 个文件
                </span>
              </div>
              
              <MediaGallery
                mediaFiles={imageFiles}
                isLoading={isLoading}
                onDownload={downloadMedia}
                onDelete={deleteMedia}
                formatFileSize={formatFileSize}
                formatDate={formatDate}
                sectionTitle="暂无照片文件"
                mediaType="image"
              />
            </motion.section>
            
            {/* 视频区域 */}
            <motion.section
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.5 }}
            >
              <div className="mb-6 flex items-center justify-between">
                <h2 className="text-2xl font-bold flex items-center gap-2">
                  <i className="fa-solid fa-video text-purple-500"></i>
                  视频
                </h2>
                <span className="text-sm px-3 py-1 rounded-full bg-purple-100 text-purple-700 dark:bg-purple-900 dark:text-purple-300">
                  {videoFiles.length} 个文件
                </span>
              </div>
              
              <MediaGallery
                mediaFiles={videoFiles}
                isLoading={isLoading}
                onDownload={downloadMedia}
                onDelete={deleteMedia}
                formatFileSize={formatFileSize}
                formatDate={formatDate}
                sectionTitle="暂无视频文件"
                mediaType="video"
              />
            </motion.section>
          </motion.div>
        </main>
        
        {/* 页脚 */}
        <footer className="border-t border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900 py-6">
          <div className="container mx-auto px-4 text-center text-gray-500 dark:text-gray-400 text-sm">
            <p>© {new Date().getFullYear()} 媒体管理器 | 所有文件均存储在您的火山引擎ECS服务器上</p>
          </div>
        </footer>
      </div>
    </AuthContext.Provider>
  );
};

export default App;