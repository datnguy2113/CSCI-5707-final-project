import { Route, Routes } from "react-router";
import HomePage from "./pages/HomePage";
import TournamentPage from "./pages/TournamentPage";

const App = () => {
  return (
    <Routes>
      <Route path="/" element={<HomePage/>}/>
      <Route path="/tournament/:tourid" element={<TournamentPage/>}/>
    </Routes>
  );
};

export default App