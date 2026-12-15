const request = async <T>(path: string) : Promise<T> => {
    const response = await fetch(path);
    const body = await response.json() as T
    return body;
}


export const api = {
    get: <T>(path: string) => request<T>(path)
}