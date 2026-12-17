export type Rank = {
    tid: number,
    team_name: number,
    wins: number,
    losses: number,
    is_boy: number,
    win_rate: number
}

const RankCard = ({rank, order}: {rank: Rank, order: number}) => {
    return (
        <tr className="text-center border-2">
            <td className="p-[1em]">{order}</td>
            <td className="p-[1em]">{rank.team_name}</td>
            <td className="flex items-center justify-center">
                <div className="w-[1em] h-[1em] rounded-[50%] border-2 mt-[1.3em]"
                    style={
                        {
                            backgroundColor: rank.is_boy ? "#7EACB5" : "#BF4646"
                        }
                    }
                ></div>
            </td>
            <td className="p-[1em]">{rank.wins}</td>
            <td className="p-[1em]">{rank.losses}</td>
            <td className="p-[1em]">{rank.win_rate.toFixed(2)}</td>
        </tr>
    )
};

export default RankCard;