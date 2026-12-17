import type { Game } from "../cards/GameCard";
import GameCard from "../cards/GameCard";

const GameList = ({games} : {games: Game[]}) => {
    return (
        <table>
            <thead>
                <tr className="border-2 font-bold text-[1.2rem] bg-[#EDDCC6] text-center">
                    <td className="p-[1em]">Date</td>
                    <td>Home</td>
                    <td>Away</td>
                    <td>Score</td>
                    <td>Location</td>
                    <td className="p-[1em]">Referee</td>
                </tr>
            </thead>
            <tbody>
                {games.map(game => (
                <GameCard
                    game={game}
                />
            ))}
            </tbody>
        </table>
    );
};

export default GameList;