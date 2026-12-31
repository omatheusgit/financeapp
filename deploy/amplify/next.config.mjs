/** @type {import('next').NextConfig} */
export default {
    // The Go server owns the URLs, trailing slashes included.
    skipTrailingSlashRedirect: true,
    // The server binary, the built frontend and the conf files are not imported by any JS file,
    // so they have to be listed to reach the compute bundle.
    outputFileTracingIncludes: {
        '/\\[\\[...path\\]\\]': ['./server/**/*']
    },
    outputFileTracingRoot: import.meta.dirname
};
