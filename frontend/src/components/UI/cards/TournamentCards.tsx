import { Link, useNavigate } from "react-router";
import { MONTHS } from "../../../pages/HomePage";

export type Tournament = {
    tourid: number,
    name: string,
    day: number,
    month: number,
    year: number,
    teams_num: number
}

type TournamentCardsType = {
    tournament: Tournament
}

const TournamentCards = ({tournament}: TournamentCardsType) => {
    const navigate = useNavigate();
    return (
        <tr className="cursor-pointer font-bold border-2 text-2xl" onClick={() => navigate(`/tournament/${tournament.tourid}`)}>
            <td className="p-[1em]">{tournament.name}</td>
            <td className="text-center">{`${MONTHS[tournament.month - 1]} - ${tournament.year}`}</td>
            <td className="text-center">{tournament.teams_num}</td>
        </tr>
    );
};

export default TournamentCards;