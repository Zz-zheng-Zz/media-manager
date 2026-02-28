import { createContext } from "react";

export interface AuthContextType {
  isUploadAuthenticated: boolean;
  isDownloadAuthenticated: boolean;
  isDeleteAuthenticated: boolean;
  setUploadAuthenticated: (value: boolean) => void;
  setDownloadAuthenticated: (value: boolean) => void;
  setDeleteAuthenticated: (value: boolean) => void;
  logout: () => void;
}

export const AuthContext = createContext<AuthContextType>({
  isUploadAuthenticated: true,
  isDownloadAuthenticated: true,
  isDeleteAuthenticated: true,
  setUploadAuthenticated: () => {},
  setDownloadAuthenticated: () => {},
  setDeleteAuthenticated: () => {},
  logout: () => {},
});