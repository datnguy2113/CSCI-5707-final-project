import { useContext, useEffect, useState } from "react";
import { useParams, useSearchParams } from "react-router";
import type { Team } from "../components/UI/cards/TeamCard";
import fetchTeamById from "../utils/fetchTeamById";
import UrlContext, { type UrlList } from "../contexts/UrlContexts";
import type { Score } from "../utils/fetchScoreByTeamIdAndTournamentId";
import fetchScoresByTeamIdAndTournamentId from "../utils/fetchScoreByTeamIdAndTournamentId";
import Chart from "../features/Charts";
import type { Game } from "../components/UI/cards/GameCard";
import GameList from "../components/UI/lists/GameList";
import fetchGamesPlayedByTeamIdAndTournamentId from "../utils/fetchGamePlayedByTeamIdAndTournamentId";
import ShowWLContexts from "../contexts/ShowWLContext";
import StandingInfor from "../components/UI/Standing";

const TeamPage = () => {
    const {tid} = useParams();
    const [team, setTeam] = useState<Team | null>(null);
    const [scores, setScores] = useState<Score[]>([]);
    const [searchParam, setSearchParam] = useSearchParams();
    const [games, setGames] = useState<Game[]>([]);
    const urlList = useContext(UrlContext) as UrlList;
    const tourid = Number(searchParam.get("tourid"));
    useEffect(() => {
        fetchTeamById(urlList.teamURL + `/${tid}`).then(team => setTeam(team));
        fetchScoresByTeamIdAndTournamentId(urlList.statURL + `/score?tourid=${tourid}&tid=${tid}`)
        .then(scores => setScores(scores));
        fetchGamesPlayedByTeamIdAndTournamentId(urlList.gameURL + `/team/${tid}?tourid=${tourid}`)
        .then(games => setGames(games));
    }, []);
    return (
        <div>
            <p className="font-bold text-3xl">{team && team.name}</p>
            <StandingInfor
                tid={Number(tid)}
                tourid={tourid}
            />
            <Chart
                    bars={scores.map((score, i) => {
                        return {
                            xLabel: `game ${i + 1}`,
                            data: score.score
                        }
                    })}
            />
            <ShowWLContexts
                value={{
                    teamId: Number(tid)
                }}
            >
                <GameList
                    games={games}
                />
            </ShowWLContexts>
        </div>
    );
};

export default TeamPage;