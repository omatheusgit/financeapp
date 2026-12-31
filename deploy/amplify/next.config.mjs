/** @type {import('next').NextConfig} */
export default {
    // The Go server owns the URLs, trailing slashes included.
    skipTrailingSlashRedirect: true,
    // Unused here. sharp is a native package of the build machine, and the code runs on arm64.
    images: { unoptimized: true },
    outputFileTracingExcludes: {
        '/*': ['./node_modules/sharp/**', './node_modules/@img/**'],
        'next-server': ['./node_modules/sharp/**', './node_modules/@img/**']
    },
    // The server binary, the built frontend and the conf files are not imported by any JS file,
    // so they have to be listed to reach the compute bundle.
    outputFileTracingIncludes: {
        '/\\[\\[...path\\]\\]': ['./server/**/*']
    },
    outputFileTracingRoot: import.meta.dirname
};
