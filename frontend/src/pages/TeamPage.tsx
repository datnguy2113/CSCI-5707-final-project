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
import TournamentStatList from "../components/UI/lists/TournamentStatList";
import useTournamentStartList from "../hooks/useTournamentStatList";
import DoulbeBarChart from "../features/DoubleBarChart";

type State = "games" | "tournaments";

const TeamPage = () => {
    const {tid} = useParams();
    const [team, setTeam] = useState<Team | null>(null);
    const [scores, setScores] = useState<Score[]>([]);
    const [searchParam, setSearchParam] = useSearchParams();
    const [games, setGames] = useState<Game[]>([]);
    const urlList = useContext(UrlContext) as UrlList;
    const tourid = Number(searchParam.get("tourid"));
    const [state, setState] = useState<State>("games");
    const tournamentStats = useTournamentStartList(Number(tid));

    const handleUrlChange = (state: State) => {
        setSearchParam((prev: URLSearchParams) => {
            prev.set("state", state);
            return prev;
        })
    }

    useEffect(() => {
        fetchTeamById(urlList.teamURL + `/${tid}`).then(team => setTeam(team));
        fetchScoresByTeamIdAndTournamentId(urlList.statURL + `/score?tourid=${tourid}&tid=${tid}`)
        .then(scores => setScores(scores));
        fetchGamesPlayedByTeamIdAndTournamentId(urlList.gameURL + `/team/${tid}?tourid=${tourid}`)
        .then(games => setGames(games));
    }, []);
    return (
        <div className="flex flex-col gap-4">
            <p className="font-bold text-2xl">{team && team.name}</p>
            <StandingInfor
                tid={Number(tid)}
                tourid={tourid}
            />
            {
                state === "games" &&
                <DoulbeBarChart
                    barScale={5}
                    bars={games.map((games, i) => {
                        return {
                            xLabel: `game ${i + 1}`,
                            data1: games.home_team_score,
                            data2: games.away_team_score,
                            color1: "#7EACB5",
                            color2: "#BF4646"
                        }
                    })}
                />
            }
             {
                state === "tournaments" &&
                <Chart
                    bars={tournamentStats.map(stat => {
                        return {
                            xLabel: stat.name,
                            data: stat.avg_score
                        }
                    })}
                    barScale={5}
                />
            }
            <div
                className="flex"
            >
                <button 
                    className=" p-[.5em] cursor-pointer font-bold grow"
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
                            backgroundColor: state === "tournaments" ? "black" : "white",
                            color: state == "tournaments" ? "white" : "black"
                        }
                    }
                    onClick={() => {
                        setState("tournaments");
                        handleUrlChange("tournaments");
                    }}
                >
                    Tournaments
                </button>
            </div>
            {state === "games" && (
                <ShowWLContexts
                    value={{
                        teamId: Number(tid)
                    }}
                >
                    <GameList
                        games={games}
                    />
                </ShowWLContexts>
            )}
            {
                state === "tournaments" && (
                    <TournamentStatList
                        id={Number(tid)}
                    />
                )
            }
        </div>
    );
};

export default TeamPage;