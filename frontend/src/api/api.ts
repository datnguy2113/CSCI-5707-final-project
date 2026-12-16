const PATH = import.meta.env.VITE_API_URL;

const request = async <T>(path: string) : Promise<T> => {
    const response = await fetch(path);
    const body = await response.json() as T
    return body;
}


export const api = {
    get: <T>(endPoint: string) => request<T>(`${PATH}${endPoint}`)
}