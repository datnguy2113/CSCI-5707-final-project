import { useContext } from "react";
import ShowWLContexts from "../../../contexts/ShowWLContext";

export type Game = {
    gameId: number,
    day: number,
    month: number,
    year: number,
    home_team_id: number,
    home_team_name: string,
    home_team_score: number,
    away_team_id: number,
    away_team_name: string,
    away_team_score: number,
    field: number,
    referee: string
}

const MONTHS = ["January", "Febuary", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

const GameCard = ({game}: {game: Game}) => {
    const context = useContext(ShowWLContexts);
    const showingWL = context != null;
    let winning = false;
    if (showingWL) {
        winning = (game.home_team_id == context.teamId && game.home_team_score > game.away_team_score)
                   || (game.away_team_id == context.teamId && game.away_team_score > game.home_team_score)
    }
    return (
        <tr className="border-2 font-bold text-[1.1rem] text-center">
            <td className="p-[1em] whitespace-nowrap">{`${MONTHS[game.month - 1]} ${game.year}`}</td>
            <td>{game.home_team_name}</td>
            <td>{game.away_team_name}</td>
            <td className="px-[1em] whitespace-nowrap">{`${showingWL ? (winning ? "W" : "L") : ""}${game.home_team_score}-${game.away_team_score}`}</td>
            <td className="px-[1em]">{`field: ${game.field ? game.field : "N/A"}`}</td>
            <td className="px-[1em]">{game.referee}</td>
        </tr>
        
    );
};

export default GameCard;