import { useEffect, useState } from "react";
import type { Game } from "../components/UI/cards/GameCard";
import gameService from "../services/gameServices";

const useGameList = (tid: number, tourid: number) => {
    const [games, setGames] = useState<Game[]>([]);
    
    useEffect(() => {
        if (tid) {

        }
        else {
            gameService.getByTournamentId(tourid)
            .then(games => setGames(games))
        }
    }, []);

    return games;
};

export default useGameList;