import { Link, useNavigate, useParams, useSearchParams } from "react-router";

export type Team = {
    tid: number,
    name: string,
    min_age: number,
    max_age: number,
    is_boy: boolean,
    avg_score: number
}

type TeamCardType = {
    team: Team,
    order: number
}

const TeamCard = ({team, order} : TeamCardType) => {
    const {tourid} = useParams();
    const navigate = useNavigate();

    return (
        <tr className="border-2 cursor-pointer text-center" onClick={() => navigate(`/team/${team.tid}?tourid=${tourid}`)}>
            <td className="p-[1em]">{order}</td>
            <td>{team.name}</td>
            <td className="flex items-center justify-center">
                <div className="w-[1em] h-[1em] rounded-[50%] border-2 mt-[1.2em]"
                    style={
                        {
                            backgroundColor: team.is_boy ? "#7EACB5" : "#BF4646"
                        }
                    }
                ></div>
            </td>
            <td>{`${team.min_age}-${team.max_age}`}</td>
            <td>{team.avg_score.toFixed(2)}</td>
        </tr>
    );
};

export default TeamCard;