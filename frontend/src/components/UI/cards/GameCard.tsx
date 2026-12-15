import { useContext } from "react";
import ShowWLContexts from "../../../contexts/ShowWLContext";

export type Game = {
    gameId: number,
    date: Date,
    home_team_id: number,
    home_team_name: string,
    home_team_score: number,
    away_team_id: number,
    away_team_name: string,
    away_team_score: number,
    field: number,
    referee: string
}

const GameCard = ({game}: {game: Game}) => {
    const context = useContext(ShowWLContexts);
    const showingWL = context != null;
    let winning = false;
    if (showingWL) {
        winning = (game.home_team_id == context.teamId && game.home_team_score > game.away_team_score)
                   || (game.away_team_id == context.teamId && game.away_team_score > game.home_team_score)
    }
    return (
        <div className="flex flex-col gap-3 border-2">
            <p>{game.date.toString()}</p>
            <div className="flex gap-4 justify-between items-center">
                <p className="text-2xl font-bold">{game.home_team_name}</p>
                <div className="flex gap-3 items-center font-bold text-3xl">
                    {showingWL && <p>{`${winning ? "W" : "L"}`}</p>}
                    <p>{game.home_team_score}</p>
                    <p>-</p>
                    <p>{game.away_team_score}</p>
                </div>
                <p className="text-2xl font-bold">{game.away_team_name}</p>
            </div>
            <div>
                <p>{`Field: ${game.field}`}</p>
                <p>{`Referee: ${game.referee}`}</p>
            </div>
        </div>
    );
};

export default GameCard;