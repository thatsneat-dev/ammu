#!/bin/bash

# inspiration: https://github.com/firedevelop/id0000512-Scripts-for-Audio-Clean-Edition-Master-PosProduction/blob/master/id0000511-Script-Audio-add-tags-id3tags-metadata/script.sh

# get directory & file info
BASE_DIR="/Users/taylrfnt/Downloads/Gold_Chain"
FILENAMES=$(ls "${BASE_DIR}")
TEMP_DIR="${BASE_DIR}/temp"
FINAL_DIR="${BASE_DIR}/final"


# METADATA
ALBUM_TITLE="Gold Chain"
ALBUM_TRACK_COUNT="15"
ALBUM_ARTIST="Peanuts"
ALBUM_YEAR="2024"
ALBUM_GENRE=""
ALBUM_METADTA_TPE2="${ALBUM_ARTIST} ${ALBUM_TITLE}"
ALBUM_COVER_FILE="${BASE_DIR}/../cover.jpeg"

# make some directories to store things in
if [ ! -d ${TEMP_DIR} ]; then
    mkdir -p ${TEMP_DIR}
fi

if [ ! -d ${FINAL_DIR} ]; then
    mkdir -p ${FINAL_DIR}
fi

# do all the ffmpeg things
COUNTER=1
for file in ${FILENAMES}; do
    # get rid of the '##_' prefix, we need this a lot so store in a temp var
    TRIMMED_FILE="${file:3}"
    # add metadata & save to temp
    ffmpeg -y -i "${BASE_DIR}/${file}" \
    -vn -ar 44100 -b:a 128k \
    -metadata title="$(echo ${TRIMMED_FILE%.*} | tr '_' ' ')" \
    -metadata artist="${ALBUM_ARTIST}" \
    -metadata album="${ALBUM_TITLE}" \
    -metadata track="${COUNTER}/${ALBUM_TRACK_COUNT}" \
    -metadata year="${ALBUM_YEAR}" \
    -metadata genre="${ALBUM_GENRE}" \
    -metadata TPE2="${ALBUM_METADTA_TPE2}" \
    "${TEMP_DIR}/${file}" \
    & wait $!
    # add the cover and save to final
    ffmpeg -i "${TEMP_DIR}/${file}" -i ${ALBUM_COVER_FILE} \
    -c copy \
    -map 0 -map 1 \
    -metadata:s:v title="Album cover" -metadata:s:v commnent="Cover (front)" \
    "${FINAL_DIR}/${TRIMMED_FILE}" \
    & wait $!
    # rename for easier imports to other services
    # count underscores, if there isn't one then we don't need to rename
    CHAR_COUNT=$(echo ${TRIMMED_FILE} | tr -cd '_' | wc -c)
    if [ ${CHAR_COUNT} -gt 0 ]; then
        mv ${FINAL_DIR}/${TRIMMED_FILE} "${FINAL_DIR}/$(echo ${TRIMMED_FILE} | tr '_' ' ')"
    fi
    ((COUNTER++))
done
