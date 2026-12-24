import { Route, Routes, Link } from "react-router";
import { TopicsListPage } from "./pages/TopicsListPage";
import { TopicDetailsPage } from "./pages/TopicDetailsPage";
import { PostDetailsPage } from "./pages/PostDetailsPage";
import { AppBar, Container, Toolbar, Typography } from "@mui/material";

function App() {
  return (
    <>
      <AppBar position="sticky">
        <Toolbar>
          <Typography
            variant="h4"
            component={Link}
            to={"/"}
            sx={{ color: "white", textDecoration: "none" }}
          >
            Gossipping Over Meals
          </Typography>
        </Toolbar>
      </AppBar>
      <Container maxWidth="md" sx={{ py: 4 }}>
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
