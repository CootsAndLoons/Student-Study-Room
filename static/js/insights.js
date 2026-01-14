      // Sample study data - replace with actual data from backend
      const studyData = generateSampleData();

      function generateSampleData() {
        const data = {};
        const today = new Date();
        for (let i = 365; i >= 0; i--) {
          const date = new Date(today);
          date.setDate(date.getDate() - i);
          const dateStr = date.toISOString().split('T')[0];
          // 30% chance of no study, otherwise random study time between 0 and 8 hours
          data[dateStr] = Math.random() < 0.3 ? 0 : Math.random() * 8;
        }
        return data;
      }

      // Initialize Chart
      function initChart() {
        const ctx = document.getElementById('studyChart').getContext('2d');
        const labels = [];
        const thisWeekData = [];
        const lastWeekData = [];
        const barColors = [];
        
        // Get last 7 days (this week) and previous 7 days (last week)
        for (let i = 6; i >= 0; i--) {
          const date = new Date();
          date.setDate(date.getDate() - i);
          const dateStr = date.toISOString().split('T')[0];
          
          const lastWeekDate = new Date();
          lastWeekDate.setDate(lastWeekDate.getDate() - i - 7);
          const lastWeekDateStr = lastWeekDate.toISOString().split('T')[0];
          
          labels.push(date.toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' }));
          
          const thisWeekHours = (studyData[dateStr] || 0);
          const lastWeekHours = (studyData[lastWeekDateStr] || 0);
          
          thisWeekData.push(thisWeekHours.toFixed(1));
          lastWeekData.push(lastWeekHours.toFixed(1));
          
          // Color based on improvement
          if (thisWeekHours > lastWeekHours) {
            barColors.push('rgba(40, 117, 166, 0.8)'); // Darker blue for improvement
          } else if (thisWeekHours < lastWeekHours) {
            barColors.push('rgba(157, 214, 245, 0.8)'); // Light blue for decline
          } else {
            barColors.push('rgba(79, 168, 214, 0.8)'); // Medium blue for same
          }
        }

        // Calculate differences for display
        const differences = thisWeekData.map((val, idx) => {
          const diff = parseFloat(val) - parseFloat(lastWeekData[idx]);
          return diff;
        });

        new Chart(ctx, {
          type: 'bar',
          data: {
            labels: labels,
            datasets: [{
              label: 'Last Week',
              data: lastWeekData,
              backgroundColor: 'rgba(200, 200, 200, 0.4)',
              borderColor: 'rgba(150, 150, 150, 0.8)',
              borderWidth: 1,
              borderRadius: 6,
              barPercentage: 0.9,
              categoryPercentage: 0.8,
            }, {
              label: 'This Week',
              data: thisWeekData,
              backgroundColor: barColors,
              borderColor: barColors.map(color => color.replace('0.8', '1')),
              borderWidth: 2,
              borderRadius: 6,
              barPercentage: 0.9,
              categoryPercentage: 0.8,
            }]
          },
          options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
              legend: {
                display: true,
                position: 'top',
                labels: {
                  usePointStyle: true,
                  padding: 15
                }
              }
            },
            scales: {
              y: {
                beginAtZero: true,
                ticks: {
                  callback: function(value) {
                    return value + 'h';
                  }
                }
              }
            }
          },
          plugins: [{
            afterDatasetsDraw: function(chart) {
              const ctx = chart.ctx;
              chart.data.datasets.forEach((dataset, datasetIndex) => {
                if (datasetIndex === 1) { // Only for "This Week" dataset
                  const meta = chart.getDatasetMeta(datasetIndex);
                  meta.data.forEach((bar, index) => {
                    const diff = differences[index];
                    if (diff !== 0) {
                      const text = (diff > 0 ? '+' : '') + diff.toFixed(1) + 'h';
                      
                      // Set color based on difference
                      if (diff > 0) {
                        ctx.fillStyle = '#2875a6'; // Dark blue for positive
                      } else {
                        ctx.fillStyle = '#9dd6f5'; // Light blue for negative
                      }
                      
                      ctx.font = 'bold 11px Arial';
                      ctx.textAlign = 'center';
                      ctx.textBaseline = 'bottom';
                      
                      const x = bar.x;
                      const y = bar.y - 5;
                      
                      ctx.fillText(text, x, y);
                    }
                  });
                }
              });
            }
          }]
        });
      }

      // Initialize Heatmap (GitHub style)
      function initHeatmap() {
        const heatmap = document.getElementById('heatmap');
        const tooltip = document.getElementById('heatmapTooltip');
        const today = new Date();
        
        // Calculate start date (52 weeks ago)
        const startDate = new Date(today);
        startDate.setDate(startDate.getDate() - 364);
        
        // Adjust to start on Sunday
        const dayOfWeek = startDate.getDay();
        if (dayOfWeek !== 0) {
          startDate.setDate(startDate.getDate() - dayOfWeek);
        }
        
        let currentDate = new Date(startDate);
        
        // Create all days
        while (currentDate <= today) {
          const dayDiv = document.createElement('div');
          dayDiv.className = 'heatmap-day';
          
          const dateStr = currentDate.toISOString().split('T')[0];
          const hours = studyData[dateStr] || 0;
          
          // Determine color level
          let level = 0;
          if (hours === 0) level = 0;
          else if (hours < 2) level = 1;
          else if (hours < 4) level = 2;
          else if (hours < 6) level = 3;
          else level = 4;
          
          dayDiv.classList.add(`level-${level}`);
          
          // Store date for tooltip
          const displayDate = new Date(currentDate);
          
          // Add hover tooltip
          dayDiv.addEventListener('mouseenter', (e) => {
            const formattedDate = displayDate.toLocaleDateString('en-US', { 
              weekday: 'short',
              month: 'short', 
              day: 'numeric',
              year: 'numeric'
            });
            tooltip.textContent = `${formattedDate}: ${hours.toFixed(1)} hours`;
            tooltip.style.display = 'block';
            tooltip.style.left = (e.clientX + 10) + 'px';
            tooltip.style.top = (e.clientY - 30) + 'px';
          });
          
          dayDiv.addEventListener('mousemove', (e) => {
            tooltip.style.left = (e.clientX + 10) + 'px';
            tooltip.style.top = (e.clientY - 30) + 'px';
          });
          
          dayDiv.addEventListener('mouseleave', () => {
            tooltip.style.display = 'none';
          });
          
          heatmap.appendChild(dayDiv);
          currentDate.setDate(currentDate.getDate() + 1);
        }
      }

      // Calculate statistics
      function calculateStats() {
        const values = Object.values(studyData);
        const total = values.reduce((sum, val) => sum + val, 0);
        
        // This week (last 7 days)
        const thisWeek = [];
        for (let i = 6; i >= 0; i--) {
          const date = new Date();
          date.setDate(date.getDate() - i);
          const dateStr = date.toISOString().split('T')[0];
          thisWeek.push(studyData[dateStr] || 0);
        }
        const thisWeekTotal = thisWeek.reduce((sum, val) => sum + val, 0);
        
        // Previous week (7-13 days ago)
        const previousWeek = [];
        for (let i = 13; i >= 7; i--) {
          const date = new Date();
          date.setDate(date.getDate() - i);
          const dateStr = date.toISOString().split('T')[0];
          previousWeek.push(studyData[dateStr] || 0);
        }
        const previousWeekTotal = previousWeek.reduce((sum, val) => sum + val, 0);
        
        // Calculate week difference
        const weekDifference = thisWeekTotal - previousWeekTotal;
        
        // Daily average (last 7 days)
        const avgLast7 = thisWeekTotal / 7;
        
        // Daily average (previous 7 days)
        const avgPrevious7 = previousWeekTotal / 7;
        
        // Calculate average difference
        const avgDifference = avgLast7 - avgPrevious7;
        
        // Streak (randomized 0-9 for demo)
        let streak = Math.floor(Math.random() * 10);
        
        document.getElementById('totalHours').textContent = total.toFixed(0);
        document.getElementById('thisWeek').textContent = thisWeekTotal.toFixed(1) + 'h';
        document.getElementById('avgDaily').textContent = avgLast7.toFixed(1) + 'h';
        document.getElementById('currentStreak').textContent = streak;
        
        // Display week comparison
        const comparisonEl = document.getElementById('weekComparison');
        if (weekDifference > 0) {
          comparisonEl.textContent = `+${weekDifference.toFixed(1)}h than last week`;
          comparisonEl.className = 'stat-comparison positive';
        } else if (weekDifference < 0) {
          comparisonEl.textContent = `${weekDifference.toFixed(1)}h than last week`;
          comparisonEl.className = 'stat-comparison negative';
        } else {
          comparisonEl.textContent = 'Same as last week';
          comparisonEl.className = 'stat-comparison neutral';
        }
        
        // Display daily average comparison
        const avgComparisonEl = document.getElementById('avgComparison');
        if (avgDifference > 0) {
          avgComparisonEl.textContent = `+${avgDifference.toFixed(1)}h than prev 7 days`;
          avgComparisonEl.className = 'stat-comparison positive';
        } else if (avgDifference < 0) {
          avgComparisonEl.textContent = `${avgDifference.toFixed(1)}h than prev 7 days`;
          avgComparisonEl.className = 'stat-comparison negative';
        } else {
          avgComparisonEl.textContent = 'Same as prev 7 days';
          avgComparisonEl.className = 'stat-comparison neutral';
        }
        
        // Display streak message
        const streakMessageEl = document.getElementById('streakMessage');
        if (streak === 0) {
          streakMessageEl.textContent = 'Start your streak today!';
          streakMessageEl.className = 'stat-comparison neutral';
        } else if (streak >= 1 && streak <= 3) {
          streakMessageEl.textContent = 'Keep it up! 🔥';
          streakMessageEl.className = 'stat-comparison positive';
        } else if (streak >= 4 && streak <= 6) {
          streakMessageEl.textContent = 'You\'re on fire! 🚀';
          streakMessageEl.className = 'stat-comparison positive';
        } else if (streak >= 7) {
          streakMessageEl.textContent = 'Amazing consistency! ⭐';
          streakMessageEl.className = 'stat-comparison positive';
        }
      }

      // Initialize everything on page load
      window.addEventListener('DOMContentLoaded', () => {
        calculateStats();
        initChart();
        initHeatmap();
        initDateRangePicker();
      });

      // Date Range Picker Functionality
      let pieChart = null;

      function initDateRangePicker() {
        const startDateInput = document.getElementById('startDate');
        const endDateInput = document.getElementById('endDate');
        const analyzeBtn = document.getElementById('analyzeDateRange');

        // Set default dates (last 7 days)
        const today = new Date();
        const lastWeek = new Date();
        lastWeek.setDate(today.getDate() - 7);

        startDateInput.value = formatDateForInput(lastWeek);
        endDateInput.value = formatDateForInput(today);

        // Set max date to today
        startDateInput.max = formatDateForInput(today);
        endDateInput.max = formatDateForInput(today);

        analyzeBtn.addEventListener('click', () => {
          const startDate = startDateInput.value;
          const endDate = endDateInput.value;

          if (!startDate || !endDate) {
            alert('Please select both start and end dates');
            return;
          }

          if (new Date(startDate) > new Date(endDate)) {
            alert('Start date must be before end date');
            return;
          }

          fetchDateRangeData(startDate, endDate);
        });

        // Update end date min when start date changes
        startDateInput.addEventListener('change', () => {
          endDateInput.min = startDateInput.value;
        });
      }

      function formatDateForInput(date) {
        return date.toISOString().split('T')[0];
      }

      async function fetchDateRangeData(startDate, endDate) {
        try {
          const response = await fetch(`/api/insights/date-range?startDate=${startDate}&endDate=${endDate}`);
          
          if (!response.ok) {
            throw new Error('Failed to fetch study data');
          }

          const data = await response.json();
          displayDateRangeResults(data);
        } catch (error) {
          console.error('Error fetching date range data:', error);
          alert('Failed to load study data. Please try again.');
        }
      }

      function displayDateRangeResults(data) {
        const resultsContainer = document.getElementById('dateRangeResults');
        const resultsTitle = document.getElementById('resultsTitle');
        const resultsSubtitle = document.getElementById('resultsSubtitle');
        const subjectsGrid = document.getElementById('subjectsGrid');

        // Show results container
        resultsContainer.style.display = 'block';

        // Format dates for display
        const startDate = new Date(data.startDate);
        const endDate = new Date(data.endDate);
        const dateRangeText = `${startDate.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })} - ${endDate.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })}`;

        resultsSubtitle.textContent = dateRangeText;

        // Calculate total time
        const totalSeconds = data.subjects.reduce((sum, subject) => sum + subject.totalTime, 0);
        
        if (totalSeconds === 0 || data.subjects.length === 0) {
          subjectsGrid.innerHTML = `
            <div class="no-data-message" style="grid-column: 1 / -1;">
              <div style="font-size: 48px; margin-bottom: 15px;">📚</div>
              <p>No study sessions found for this date range.</p>
              <p style="font-size: 14px; margin-top: 10px;">Try selecting a different date range or start studying!</p>
            </div>
          `;
          
          // Destroy pie chart if it exists
          if (pieChart) {
            pieChart.destroy();
            pieChart = null;
          }
          return;
        }

        resultsTitle.textContent = `Total: ${formatTime(totalSeconds)}`;

        // Clear previous results
        subjectsGrid.innerHTML = '';

        // Sort subjects by total time (highest first)
        const sortedSubjects = [...data.subjects].sort((a, b) => b.totalTime - a.totalTime);

        // Create subject cards
        sortedSubjects.forEach((subject, index) => {
          if (subject.totalTime > 0) {
            const percentage = ((subject.totalTime / totalSeconds) * 100).toFixed(1);
            const card = document.createElement('div');
            card.className = 'subject-card';
            
            // Different border colors for variety
            const colors = ['#4fa8d6', '#2875a6', '#184e6c', '#9dd6f5', '#5bc0de'];
            card.style.borderLeftColor = colors[index % colors.length];

            card.innerHTML = `
              <div class="subject-card-name">${subject.subjectName}</div>
              <div class="subject-card-time">${formatTime(subject.totalTime)}</div>
              <div class="subject-card-label">${percentage}% of total time</div>
            `;

            subjectsGrid.appendChild(card);
          }
        });

        // Create/update pie chart
        updatePieChart(sortedSubjects.filter(s => s.totalTime > 0));
      }

      function formatTime(seconds) {
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        
        if (hours > 0) {
          return `${hours}h ${minutes}m`;
        }
        return `${minutes}m`;
      }

      function updatePieChart(subjects) {
        const ctx = document.getElementById('subjectPieChart').getContext('2d');
        
        // Destroy previous chart if exists
        if (pieChart) {
          pieChart.destroy();
        }

        const colors = [
          'rgba(79, 168, 214, 0.8)',
          'rgba(40, 117, 166, 0.8)',
          'rgba(24, 78, 108, 0.8)',
          'rgba(157, 214, 245, 0.8)',
          'rgba(91, 192, 222, 0.8)',
          'rgba(102, 187, 225, 0.8)',
          'rgba(58, 146, 194, 0.8)'
        ];

        const borderColors = colors.map(color => color.replace('0.8', '1'));

        pieChart = new Chart(ctx, {
          type: 'pie',
          data: {
            labels: subjects.map(s => s.subjectName),
            datasets: [{
              data: subjects.map(s => (s.totalTime / 3600).toFixed(2)), // Convert to hours
              backgroundColor: colors,
              borderColor: borderColors,
              borderWidth: 2
            }]
          },
          options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
              legend: {
                position: 'bottom',
                labels: {
                  padding: 15,
                  font: {
                    size: 12
                  }
                }
              },
              tooltip: {
                callbacks: {
                  label: function(context) {
                    const label = context.label || '';
                    const value = context.parsed;
                    const total = context.dataset.data.reduce((a, b) => a + b, 0);
                    const percentage = ((value / total) * 100).toFixed(1);
                    return `${label}: ${value}h (${percentage}%)`;
                  }
                }
              }
            }
          }
        });
      }
