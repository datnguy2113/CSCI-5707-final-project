export type Rank = {
    tid: number,
    team_name: number,
    wins: number,
    losses: number,
    win_rate: number
}

const RankCard = ({rank, order}: {rank: Rank, order: number}) => {
    return (
        <div className="flex font-bold gap-4 border-2 p-[.8em] text-2xl justify-center self-center">
            <div>{order}</div>
            <p>{rank.team_name}</p>
            <div className="flex gap-3">
                <p>{rank.wins}</p>
                <p>-</p>
                <p>{rank.losses}</p>
            </div>
            <p>{rank.win_rate.toFixed(2)}</p>
        </div>
    )
};

export default RankCard;