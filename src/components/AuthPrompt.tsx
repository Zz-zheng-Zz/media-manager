import React, { useState } from 'react';
import { motion } from 'framer-motion';
import { toast } from 'sonner';
import { cn } from '@/lib/utils';
// 注意：在实际部署到ECS后，建议移除或修改认证逻辑，使用更安全的认证方式

type AuthActionType = 'upload' | 'download' | 'delete';

interface AuthPromptProps {
  onAuthenticate: () => void;
  actionType: AuthActionType;
  onClose: () => void;
}

export const AuthPrompt: React.FC<AuthPromptProps> = ({ 
  onAuthenticate, 
  actionType,
  onClose
}) => {
  const [authCode, setAuthCode] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  // 生成今天的正确认证码格式
  const getTodayAuthCode = (type: AuthActionType) => {
    const today = new Date();
    const month = String(today.getMonth() + 1).padStart(2, '0');
    const day = String(today.getDate()).padStart(2, '0');
    
    switch (type) {
      case 'upload':
        return `${month}${day}zzt`;
      case 'download':
        return `${month}${day}fy`;
      case 'delete':
        return `${month}${day}zztfy`;
      default:
        return `${month}${day}zzt`;
    }
  };

  const getActionName = (type: AuthActionType) => {
    switch (type) {
      case 'upload':
        return '上传';
      case 'download':
        return '下载';
      case 'delete':
        return '删除';
      default:
        return '操作';
    }
  };

  const getActionIcon = (type: AuthActionType) => {
    switch (type) {
      case 'upload':
        return 'fa-cloud-arrow-up';
      case 'download':
        return 'fa-download';
      case 'delete':
        return 'fa-trash';
      default:
        return 'fa-lock';
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setIsSubmitting(true);

    // 模拟验证延迟
    setTimeout(() => {
      const expectedCode = getTodayAuthCode(actionType);
      if (authCode === expectedCode) {
        onAuthenticate();
        toast.success(`认证成功！您现在可以${getActionName(actionType)}媒体文件。`);
      } else {
        toast.error(`认证失败，请输入正确的${getActionName(actionType)}指令。`);
      }
      setIsSubmitting(false);
    }, 800);
  };

  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      className="relative z-30 mx-auto w-full max-w-md rounded-2xl bg-white p-8 shadow-2xl dark:bg-gray-800"
    >
      {/* 关闭按钮 */}
      <button
        onClick={onClose}
        className="absolute right-4 top-4 rounded-full p-2 text-gray-500 hover:bg-gray-100 transition-colors dark:hover:bg-gray-700"
        aria-label="关闭"
      >
        <i className="fa-solid fa-times"></i>
      </button>
      
      <motion.div
        initial={{ scale: 0 }}
        animate={{ scale: 1 }}
        transition={{ type: 'spring', stiffness: 200, damping: 20 }}
        className="mx-auto mb-6 flex h-16 w-16 items-center justify-center rounded-full bg-primary/10 text-primary"
      >
        <i className={`fa-solid ${getActionIcon(actionType)} text-2xl`}></i>
      </motion.div>
      
      <h2 className="mb-2 text-center text-2xl font-bold text-gray-800 dark:text-white">
        {getActionName(actionType)}验证
      </h2>
      <p className="mb-6 text-center text-sm text-gray-500 dark:text-gray-400">
        请输入今天的{getActionName(actionType)}指令以解锁此功能
      </p>

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label 
            htmlFor="authCode" 
            className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300"
          >
            认证指令
          </label>
          <div className="relative">
            <span className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500 dark:text-gray-400">
              <i className="fa-solid fa-key"></i>
            </span>
            <input
              id="authCode"
              type="text"
          value={authCode}
          onChange={(e) => setAuthCode(e.target.value)}
          placeholder=""
          className={cn(
            "w-full rounded-lg border px-10 py-3 text-gray-700 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20 dark:border-gray-600 dark:bg-gray-700 dark:text-white dark:placeholder:text-gray-400"
          )}
              autoFocus
              disabled={isSubmitting}
            />
          </div>
        </div>

        <motion.button
          whileHover={{ scale: 1.02 }}
          whileTap={{ scale: 0.98 }}
          type="submit"
          className="w-full rounded-lg bg-primary px-6 py-3 text-white shadow-lg hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-primary/50 disabled:cursor-not-allowed disabled:opacity-70 dark:shadow-primary/20"
          disabled={isSubmitting}
        >
          {isSubmitting ? (
            <div className="flex items-center justify-center gap-2">
              <i className="fa-solid fa-spinner fa-spin"></i>
              <span>验证中...</span>
            </div>
          ) : (
            <div className="flex items-center justify-center gap-2">
              <i className="fa-solid fa-right-to-bracket"></i>
              <span>验证指令</span>
            </div>
          )}
        </motion.button>

         <div className="text-center text-xs text-gray-500 dark:text-gray-400">
           <p>请输入正确的{getActionName(actionType)}指令</p>
         </div>
      </form>
    </motion.div>
  );
};