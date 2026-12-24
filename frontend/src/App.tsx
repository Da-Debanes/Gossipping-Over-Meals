import { Route, Routes, Link } from "react-router";
import { TopicsListPage } from "./pages/TopicsListPage";
import { TopicDetailsPage } from "./pages/TopicDetailsPage";
import { PostDetailsPage } from "./pages/PostDetailsPage";
import { AppBar, Container, Toolbar, Typography } from "@mui/material";

function App() {
  return (
    <>
      <AppBar position="sticky" component={Link} to={"/"}>
        <Toolbar>
          <Typography variant="h4">Gossipping Over Meals</Typography>
        </Toolbar>
      </AppBar>
      <Container>
        <Routes>
          <Route path="/" element={<TopicsListPage />} />
          <Route path="/topics/:id/:slug?" element={<TopicDetailsPage />} />
          <Route path="/posts/:id" element={<PostDetailsPage />} />
        </Routes>
      </Container>
    </>
  );
}

export default App;
