import { useContext, useEffect, useState } from "react";
import { useParams, useSearchParams } from "react-router";
import fetchTournamentById from "../utils/fetchTournamentById";
import UrlContext, { type UrlList } from "../contexts/UrlContexts";
import type { Team } from "../components/UI/cards/TeamCard";
import fetchTeamByTournamentId from "../utils/fetchTeamsByTournamentId";
import TeamList from "../components/UI/lists/TeamList";

type State = "games" | "teams";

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

    const handleUrlChange = (state: State) => {
        setSearchParam((prev: URLSearchParams) => {
            prev.set("state", state);
            return prev;
        })
    }
    
    useEffect(() => {
        fetchTournamentById(urlList.tournamentURL + `/${tourid}`)
        .then(tournament => setTournamentName(tournament.name))
    }, [])

    useEffect(() => {
        if (state == "teams") {
            fetchTeamByTournamentId(urlList.teamURL + `?tourid=${tourid}`)
            .then(teams => setTeams(teams));
        }
    }, [state]);
    

    return (
        <div>
            <div>
                <p className="text-3xl font-bold">{tournamentName}</p>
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
                        }}
                    >
                        Teams
                    </button>
                </div>
                {teams && <TeamList
                    teams={teams}
                />}
            </div>
        </div>
    );
};

export default TournamentPage;