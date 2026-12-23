import { Route, Routes } from "react-router";
import { TopicsListPage } from "./pages/TopicsListPage";
import { TopicDetailsPage } from "./pages/TopicDetailsPage";
import { PostDetailsPage } from "./pages/PostDetailsPage";

function App() {
  return (
    <>
      <Routes>
        <Route path="/" element={<TopicsListPage />} />
        <Route path="/topics/:id/:slug?" element={<TopicDetailsPage />} />
        <Route path="/posts/:id" element={<PostDetailsPage />} />
      </Routes>
    </>
  );
}

export default App;
