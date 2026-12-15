import { Route, Routes } from "react-router";
import HomePage from "./pages/HomePage";
import TournamentPage from "./pages/TournamentPage";
import TeamPage from "./pages/TeamPage";

const App = () => {
  return (
    <Routes>
      <Route path="/" element={<HomePage/>}/>
      <Route path="/tournament/:tourid" element={<TournamentPage/>}/>
      <Route path="/team/:tid" element={<TeamPage/>}/>
    </Routes>
  );
};

export default App