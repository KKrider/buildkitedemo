FROM scratch
COPY dist/hello /hello
ENTRYPOINT ["/hello"]