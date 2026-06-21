// 应用根：路由 + 全局 Provider。
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter, Route, Routes } from 'react-router-dom';
import { Layout } from './components/Layout';
import { EnToZhPage } from './pages/EnToZhPage';
import { ZhToEnPage } from './pages/ZhToEnPage';
import { WordsRankingPage } from './pages/WordsRankingPage';
import { ModelConfigPage } from './pages/ModelConfigPage';
import { ThemeProvider } from './theme/ThemeProvider';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
});

export default function App() {
  return (
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <Routes>
            <Route element={<Layout />}>
              <Route index element={<EnToZhPage />} />
              <Route path="zh-to-en" element={<ZhToEnPage />} />
              <Route path="words" element={<WordsRankingPage />} />
              <Route path="config" element={<ModelConfigPage />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </QueryClientProvider>
    </ThemeProvider>
  );
}
