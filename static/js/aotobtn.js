document.querySelectorAll('.blob-btn').forEach(button => {
    button.insertAdjacentHTML('beforeend',
`<span class="blob-btn__inner">
                <span class="blob-btn__blobs">
                  <span class="blob-btn__blob"></span>
                  <span class="blob-btn__blob"></span>
                  <span class="blob-btn__blob"></span>
                  <span class="blob-btn__blob"></span>
                </span>
              </span>`);
}); 