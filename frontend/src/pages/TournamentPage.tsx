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
import DivisionList from "../components/UI/lists/DivisionList";

type State = "games" | "teams" | "rank" | "division";
export type Sort = "none" | "girl" | "boy";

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
    const [teams, setTeams] = useState<Team[]>([]);
    const [games, setGames] = useState<Game[]>([]);
    const [sort, setSort] = useState<Sort>("none");
    const avgDivScores = useAvgScoreByDivision(Number(tourid));
    const [avgScores, setAvgScores] = useState<AvgScore[]>([]);
    const ranks = useRankListInTournament(Number(tourid), sort);
    

    const handleUrlChange = (state: State) => {
        setSearchParam((prev: URLSearchParams) => {
            prev.set("state", state);
            return prev;
        })
    }
    
    useEffect(() => {
        fetchTournamentById(urlList.tournamentURL + `/${tourid}`)
        .then(tournament => setTournamentName(tournament.name));
        fetchAvgScoresByTournamentId(urlList.statURL + `/score/avg?tourid=${tourid}${sort != "none" ? `&sort=${sort}` : ""}`)
        .then(avgScores => {
            setAvgScores(avgScores)
        })
    }, [sort])

    useEffect(() => {
        if (state === "teams") {
            fetchTeamByTournamentId(urlList.teamURL + `?tourid=${tourid}${sort !== "none" ? `&sort=${sort}` : ""}`)
            .then(teams => setTeams(teams));
        }
        else if (state === "games"){
            fetchGamesByTournamentId(urlList.gameURL + `?tourid=${tourid}`)
            .then(games => setGames(games));
        }
    }, [state, sort]);
    

    return (
        <div>
            <div className="flex flex-col gap-5">
                <div>
                    <p className="text-[1.3rem] font-bold">{tournamentName}</p>
                </div>
                {state === "teams" && <Chart
                    bars={avgScores.map((avgScore, i) => {
                        return {
                            xLabel: `${i + 1}`,
                            data: avgScore.avg_score,
                            color: avgScore.is_boy ? "#7EACB5" : "#BF4646"
                        }
                    })}
                    barScale={4}
                />}
                {state === "rank" && <Chart
                    bars={ranks.map((rank, i) => {
                        return {
                            xLabel: `${i + 1}`,
                            data: rank.win_rate,
                            color: rank.is_boy ? "#7EACB5" : "#BF4646"
                        }
                    })}
                    barScale={100}
                />}
                {state === "division" && 
                (<>
                    <p className="font-semibold">Average Score By Age</p>
                    <Chart
                        bars={avgDivScores.map(avgScore => {
                            return {
                                xLabel: `${avgScore.min_age} - ${avgScore.max_age}`,
                                data: avgScore.avg_score
                            }
                        })}
                        barScale={8}
                    />
                </>
                )}
                <div className="flex">
                    <button 
                        className="p-[.5em] cursor-pointer font-bold grow"
                        style={
                            {
                                backgroundColor: state == "games" ? "black" : "white",
                                color: state == "games" ? "white" : "black"
                            }
                        }
                        onClick={() => {
                            setState("games");
                            handleUrlChange("games");
                        }}
                    >
                        Games
                    </button>
                    <button 
                        className="p-[.5em] cursor-pointer font-bold grow"
                        style={
                            {
                                backgroundColor: state == "teams" ? "black" : "white",
                                color: state == "teams" ? "white" : "black"
                            }
                        }
                        onClick={() => {
                            setState("teams");
                            handleUrlChange("teams");
                        }}
                    >
                        Teams
                    </button>
                    <button
                        className="p-[.5em] cursor-pointer font-bold grow"
                        style={
                            {
                                backgroundColor: state == "rank" ? "black" : "white",
                                color: state == "rank" ? "white" : "black"
                            }
                        }
                        onClick={() => {
                            setState("rank");
                            handleUrlChange("rank");
                        }}
                    >
                        Rank
                    </button>
                    <button
                        className="p-[.5em] cursor-pointer font-bold grow"
                        style={
                            {
                                backgroundColor: state === "division" ? "black" : "white",
                                color: state == "division" ? "white" : "black"
                            }
                        }
                        onClick={() => {
                            setState("division");
                            handleUrlChange("division");
                        }}
                    >
                        Divison
                    </button>
                </div>
                {(state === "teams" || state === "rank") && (
                    <div className="flex gap-4 font-bold self-end items-center">
                        <label >Sort:</label>
                        <select className="p-[1em] bg-[#EDDCC6] border-2" value={sort} onChange={e => setSort(e.target.value as Sort)}>
                            <option value="none">None</option>
                            <option value="girl">Girl</option>
                            <option value="boy">Boy</option>
                        </select>
                    </div>
                )}
                {state === "teams" &&
                    <>
                        <TeamList
                            teams={teams}
                        />
                </>}
                {state === "games" && <GameList
                    games={games}
                />}
                {
                    state === "rank" && <RankList
                                            tourid={Number(tourid)}
                                            sort={sort}
                    />
                }
                {
                    state === "division" && <DivisionList
                                                tourid={Number(tourid)}
                                            />
                }
            </div>
        </div>
    );
};

export default TournamentPage;