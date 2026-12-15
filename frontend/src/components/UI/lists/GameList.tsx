import type { Game } from "../cards/GameCard";
import GameCard from "../cards/GameCard";

const GameList = ({games} : {games: Game[]}) => {
    console.log(games)
    return (
        <div className="flex flex-col gap-4">
            {games.map(game => (
                <GameCard
                    game={game}
                />
            ))}
        </div>
    );
};

export default GameList;