import { Route, Routes } from "react-router";
import { TopicsListPage } from "./pages/TopicsListPage";
import { TopicDetailsPage } from "./pages/TopicDetailsPage";

function App() {
  return (
    <>
      <Routes>
        <Route path="/" element={<TopicsListPage />} />
        <Route path="/topics/:id/:slug?" element={<TopicDetailsPage />} />
      </Routes>
    </>
  );
}

export default App;
