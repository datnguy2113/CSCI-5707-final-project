export type Team = {
    tid: number,
    name: string
}

type TeamCardType = {
    team: Team
}

const TeamCard = ({team} : TeamCardType) => {
    return (
        <div className="p-[.5em] border-[.2em] rounded-[.5em]">
            <p className="font-bold text-2xl">{team.name}</p>
        </div>
    );
};

export default TeamCard;