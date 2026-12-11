import type { Team } from "../cards/TeamCard";
import TeamCard from "../cards/TeamCard";

type TeamListType = {
    teams: Team[]
}

const TeamList = ({teams} : TeamListType) => {
    return (
        <div className="flex flex-wrap gap-4">
            {teams.map(team => (
                <TeamCard
                    team={team}
                />
            ))}
        </div>
    );
};

export default TeamList;