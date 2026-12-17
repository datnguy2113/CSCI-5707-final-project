import type { Team } from "../cards/TeamCard";
import TeamCard from "../cards/TeamCard";

type TeamListType = {
    teams: Team[]
}

const TeamList = ({teams} : TeamListType) => {
    return (
        <table className="font-bold text-[1.1rem]">
            <thead className="border-2 text-center bg-[#EDDCC6]">
                <td className="p-[1em]">Order</td>
                <td>Team</td>
                <td>Gender</td>
                <td>Age</td>
                <td>Average Score</td>
            </thead>
            <tbody>
                {teams.map((team, i) => (
                <TeamCard
                    team={team}
                    order={i + 1}
                />
            ))}
            </tbody>
        </table>
    );
};

export default TeamList;