import { defineConfig } from 'orval';

export default defineConfig({
    api: {
        input: { target: '../../backend/api/openapi.yaml' },
        output: {
            mode: 'tags-split',
            target: 'src/api/generated/endpoints',
            schemas: 'src/api/generated/model',
            client: 'react-query',
            httpClient: 'fetch',
            mock: true,
            clean: true,
            override: {
                mutator: { path: 'src/api/fetcher.ts', name: 'apiFetch' },
                fetch: { includeHttpResponseReturnType: false },
                query: { signal: true },
                operations: {
                    listMessages: {
                        query: { useInfinite: true, useInfiniteQueryParam: 'cursor' },
                    },
                },
            },
        },
    },
});
