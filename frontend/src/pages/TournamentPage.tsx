import { useContext, useEffect, useState } from "react";
import { useParams, useSearchParams } from "react-router";
import fetchTournamentById from "../utils/fetchTournamentById";
import UrlContext, { type UrlList } from "../contexts/UrlContexts";
import type { Team } from "../components/UI/cards/TeamCard";
import fetchTeamByTournamentId from "../utils/fetchTeamsByTournamentId";
import TeamList from "../components/UI/lists/TeamList";
import type { Game } from "../components/UI/cards/GameCard";
import fetchGamesByTournamentId from "../utils/fetchGamesByTournamentId";
import GameList from "../components/UI/lists/GameList";
import type { AvgScore } from "../utils/fetchAvgScoresByTournamentId";
import Chart from "../features/Charts";
import fetchAvgScoresByTournamentId from "../utils/fetchAvgScoresByTournamentId";
import useAvgScoreByDivision from "../hooks/useAvgScoresByDivision";
import RankList from "../components/UI/lists/RankList";
import useRankListInTournament from "../hooks/useRankListInTournament";

type State = "games" | "teams" | "rank";

const TournamentPage = () => {
    const {tourid} = useParams();
    const urlList = useContext(UrlContext) as UrlList;
    const [tournamentName, setTournamentName] = useState<string>("");
    const [searchParam, setSearchParam] = useSearchParams();

    let initialState: State = "games";
    if (searchParam.has("state")) {
        initialState = searchParam.get("state") as State;
    }
    const [state, setState] = useState<State>(initialState);
    const [teams, setTeams] = useState<Team[] | null>(null);
    const [games, setGames] = useState<Game[] | null>(null);
    const avgDivScores = useAvgScoreByDivision(Number(tourid));
    const [avgScores, setAvgScores] = useState<AvgScore[]>([]);
    const ranks = useRankListInTournament(Number(tourid));
    

    const handleUrlChange = (state: State) => {
        setSearchParam((prev: URLSearchParams) => {
            prev.set("state", state);
            return prev;
        })
    }
    
    useEffect(() => {
        fetchTournamentById(urlList.tournamentURL + `/${tourid}`)
        .then(tournament => setTournamentName(tournament.name));
        fetchAvgScoresByTournamentId(urlList.statURL + `/score/avg?tourid=${tourid}`)
        .then(avgScores => {
            console.log(avgScores);
            setAvgScores(avgScores)
        })
    }, [])

    useEffect(() => {
        if (state === "teams") {
            fetchTeamByTournamentId(urlList.teamURL + `?tourid=${tourid}`)
            .then(teams => setTeams(teams));
        }
        else if (state === "games"){
            fetchGamesByTournamentId(urlList.gameURL + `?tourid=${tourid}`)
            .then(games => setGames(games));
        }
    }, [state]);
    

    return (
        <div>
            <div>
                <p className="text-3xl font-bold">{tournamentName}</p>
                {state === "teams" && <Chart
                    bars={avgScores.map(avgScore => {
                        return {
                            xLabel: avgScore.name,
                            data: avgScore.avg_score,
                            color: avgScore.is_boy ? "#7EACB5" : "#BF4646"
                        }
                    })}
                />}
                {state === "rank" && <Chart
                    bars={ranks.map((rank, i) => {
                        return {
                            xLabel: `${i + 1} ${rank.team_name}`,
                            data: rank.win_rate * 20
                        }
                    })}
                />}
                {/* <Chart
                    bars={avgDivScores.map(avgScore => {
                        return {
                            xLabel: `${avgScore.min_age} - ${avgScore.max_age}`,
                            data: avgScore.avg_score
                        }
                    })}
                /> */}
                <div className="flex gap-4">
                    <button 
                        className="border-2 p-[.5em] rounded-[.5em] cursor-pointer font-bold"
                        style={
                            {
                                backgroundColor: state == "games" ? "black" : "white",
                                color: state == "games" ? "white" : "black"
                            }
                        }
                        onClick={() => {
                            setState("games");
                            handleUrlChange("games");
                            setTeams(null);
                        }}
                    >
                        Games
                    </button>
                    <button 
                        className="border-2 p-[.5em] rounded-[.5em] cursor-pointer font-bold"
                        style={
                            {
                                backgroundColor: state == "teams" ? "black" : "white",
                                color: state == "teams" ? "white" : "black"
                            }
                        }
                        onClick={() => {
                            setState("teams");
                            handleUrlChange("teams");
                            setGames(null);
                        }}
                    >
                        Teams
                    </button>
                    <button
                        className="border-2 p-[.5em] rounded-[.5em] cursor-pointer font-bold"
                        style={
                            {
                                backgroundColor: state == "rank" ? "black" : "white",
                                color: state == "rank" ? "white" : "black"
                            }
                        }
                        onClick={() => {
                            setState("rank");
                            handleUrlChange("rank");
                            setGames(null);
                            setTeams(null);
                        }}
                    >
                        Rank
                    </button>
                </div>
                {teams && 
                    <>
                        <p>{`Number of team: ${teams.length}`}</p>
                        <TeamList
                            teams={teams}
                        />
                </>}
                {games && <GameList
                    games={games}
                />}
                {
                    state === "rank" && <RankList
                                            tourid={Number(tourid)}
                    />
                }
            </div>
        </div>
    );
};

export default TournamentPage;