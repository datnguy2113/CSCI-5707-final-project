import { Route, Routes } from "react-router";
import HomePage from "./pages/HomePage";
import TournamentPage from "./pages/TournamentPage";
import TeamPage from "./pages/TeamPage";
import CenterWrapper from "./components/UI/CenterWrapper";
import NavBar from "./components/UI/navs/NavBar";

const App = () => {
  return (
    <CenterWrapper>
      <NavBar/>
      <Routes>
        <Route path="/" element={<HomePage/>}/>
        <Route path="/tournament/:tourid" element={<TournamentPage/>}/>
        <Route path="/team/:tid" element={<TeamPage/>}/>
      </Routes>
    </CenterWrapper>

  );
};

export default App